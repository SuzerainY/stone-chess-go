package gauntlet

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

const (
	FaultsFile   = "faults.tsv"
	faultsHeader = "game\tcause\treason"
)

const (
	gameField = iota
	causeField
	reasonField
	rulingFields
)

type cause int

const (
	causeStone cause = iota
	causeAnchor
	causeExternal
)

var recordedCauses = map[string]cause{"anchor": causeAnchor, "external": causeExternal}

var (
	errFaults       = errors.New("bad " + FaultsFile)
	errFaultsHeader = errors.New("want the header line " + strconv.Quote(faultsHeader))
	errRulingFields = errors.New("want game, cause and reason, separated by tabs")
	errGameID       = errors.New("want the fastchess game number as a positive integer")
	errCause        = errors.New(`want the cause "anchor" or "external"`)
	errNoReason     = errors.New("want a reason")
	errRuledTwice   = errors.New("game recorded twice")
)

type ruling struct {
	line   int
	cause  cause
	reason string
}

func readFaultsFile(path string) (map[int]ruling, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[int]ruling{}, nil
	}
	if err != nil {
		return nil, err
	}
	rulings, readErr := parseFaults(f)
	if err := errors.Join(readErr, f.Close()); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rulings, nil
}

func parseFaults(r io.Reader) (map[int]ruling, error) {
	s := bufio.NewScanner(r)
	if !s.Scan() || strings.TrimSuffix(s.Text(), "\r") != faultsHeader {
		return nil, fmt.Errorf("%w: %w", errFaults, errors.Join(errFaultsHeader, s.Err()))
	}
	rulings := map[int]ruling{}
	for line := firstDataLine; s.Scan(); line++ {
		if err := addRuling(rulings, line, strings.TrimSuffix(s.Text(), "\r")); err != nil {
			return nil, fmt.Errorf("%w: line %d: %w", errFaults, line, err)
		}
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", errFaults, err)
	}
	return rulings, nil
}

func addRuling(rulings map[int]ruling, line int, text string) error {
	fields := strings.Split(text, fieldSeparator)
	if len(fields) != rulingFields {
		return errRulingFields
	}
	id, idErr := parsePositive(fields[gameField], errGameID)
	c, causeErr := parseCause(fields[causeField])
	reason := strings.TrimSpace(fields[reasonField])
	if err := errors.Join(idErr, causeErr, checkReason(reason)); err != nil {
		return err
	}
	if _, ok := rulings[id]; ok {
		return fmt.Errorf("game %d: %w", id, errRuledTwice)
	}
	rulings[id] = ruling{line: line, cause: c, reason: reason}
	return nil
}

func parseCause(text string) (cause, error) {
	c, ok := recordedCauses[text]
	if !ok {
		return causeStone, fmt.Errorf("%q: %w", text, errCause)
	}
	return c, nil
}

func checkReason(reason string) error {
	if reason == "" {
		return errNoReason
	}
	return nil
}
