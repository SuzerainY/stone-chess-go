package selfplay

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

const (
	startsHeadFormat = "games-header-sha256 %s\nscore the run's recorded %d-node search\ndraw-seed %d\nper-pool %d\n"
	startsHeadLines  = 4
	startLineFields  = 4
	startPools       = "OS"
)

var (
	ErrStartsFile = errors.New("not a starts file: a head of four lines, then one start a line")
	errStartLine  = errors.New("want a pool (O or S), a game, a ply count, a score and the UCI moves")
)

func ParseStarts(text string) ([]Start, error) {
	lines := strings.SplitAfter(text, "\n")
	if len(lines) < startsHeadLines+2 || lines[len(lines)-1] != "" {
		return nil, ErrStartsFile
	}
	head := strings.Join(lines[:startsHeadLines], "")
	var games string
	var nodes, seed uint64
	var perPool int
	_, err := fmt.Sscanf(head, startsHeadFormat, &games, &nodes, &seed, &perPool)
	if err != nil || fmt.Sprintf(startsHeadFormat, games, nodes, seed, perPool) != head {
		return nil, fmt.Errorf("%w: its head %q", ErrStartsFile, head)
	}
	body := lines[startsHeadLines : len(lines)-1]
	starts := make([]Start, len(body))
	for i, line := range body {
		s, err := parseStart(line)
		if err != nil {
			return nil, fmt.Errorf("%w: start %d: %w", ErrStartsFile, i, err)
		}
		starts[i] = s
	}
	return starts, nil
}

func parseStart(line string) (Start, error) {
	fields := strings.Fields(line)
	if len(fields) < startLineFields {
		return nil, fmt.Errorf("%q: %w", line, errStartLine)
	}
	_, errGame := strconv.ParseUint(fields[1], 10, 64)
	plies, errPlies := strconv.Atoi(fields[2])
	_, errScore := strconv.Atoi(fields[3])
	if len(fields[0]) != 1 || !strings.Contains(startPools, fields[0]) || errGame != nil || errPlies != nil ||
		errScore != nil || plies != len(fields)-startLineFields {
		return nil, fmt.Errorf("%q: %w", line, errStartLine)
	}
	p := board.StartPosition()
	s := make(Start, 0, plies)
	for _, text := range fields[startLineFields:] {
		m, err := notation.ParseUCI(&p, text)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", line, err)
		}
		s = append(s, m)
		p.Make(m)
	}
	return s, nil
}
