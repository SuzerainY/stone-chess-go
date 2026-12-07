package uci

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/SuzerainY/stone-chess-go/internal/board"
)

const (
	perftToken     = "perft"
	perftDepthBits = 8
)

var errPerftDepth = errors.New("want go perft <depth 0-255>")

func (e *Engine) goCommand(args []string) {
	if len(args) > 0 && args[0] == perftToken {
		e.perft(args[1:])
		return
	}
	e.send("bestmove 0000")
}

func (e *Engine) perft(args []string) {
	depth, err := parsePerftDepth(args)
	if err != nil {
		e.send("info string go perft rejected: " + err.Error())
		return
	}
	lines, total := divide(&e.pos, depth)
	e.send(append(lines, "", fmt.Sprintf("Nodes searched: %d", total))...)
}

func parsePerftDepth(args []string) (uint, error) {
	if len(args) != 1 {
		return 0, fmt.Errorf("%d arguments: %w", len(args), errPerftDepth)
	}
	depth, err := strconv.ParseUint(args[0], 10, perftDepthBits)
	if err != nil {
		return 0, fmt.Errorf("depth %q: %w: %w", args[0], errPerftDepth, err)
	}
	return uint(depth), nil
}

func divide(p *board.Position, depth uint) ([]string, uint64) {
	if depth == 0 {
		return nil, p.Perft(0)
	}
	var list board.MoveList
	p.GenerateLegal(&list)
	lines := make([]string, 0, list.Len())
	var total uint64
	for _, m := range list.Moves() {
		u := p.Make(m)
		nodes := p.Perft(depth - 1)
		p.Unmake(m, u)
		lines = append(lines, fmt.Sprintf("%v: %d", m, nodes))
		total += nodes
	}
	slices.Sort(lines)
	return lines, total
}
