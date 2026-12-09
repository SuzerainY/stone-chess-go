package uciclient

import (
	"fmt"
	"strings"
)

const (
	bestMoveWord = "bestmove"
	infoWord     = "info"
	ponderWord   = "ponder"
)

type slot struct {
	line   Line
	filled bool
}

type collector struct {
	slots    []slot
	bestMove string
	ponder   string
}

func (c *collector) read(text string) (bool, error) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return false, nil
	}
	switch fields[0] {
	case infoWord:
		in, err := parseInfo(fields[1:])
		if err != nil {
			return false, err
		}
		c.keep(&in)
		return false, nil
	case bestMoveWord:
		return true, c.parseBestMove(fields[1:])
	}
	return false, nil
}

func (c *collector) keep(in *info) {
	if !in.scored || in.bound != exactBound {
		return
	}
	for len(c.slots) < in.multiPV {
		c.slots = append(c.slots, slot{})
	}
	c.slots[in.multiPV-1] = slot{line: in.line, filled: true}
}

func (c *collector) parseBestMove(args []string) error {
	switch {
	case len(args) == 1:
		c.bestMove = args[0]
	case len(args) == 3 && args[1] == ponderWord:
		c.bestMove, c.ponder = args[0], args[2]
	default:
		return fmt.Errorf("%w: bestmove %q", ErrProtocol, strings.Join(args, " "))
	}
	return nil
}

func (c *collector) result() Result {
	lines := make([]Line, 0, len(c.slots))
	for _, s := range c.slots {
		if !s.filled {
			break
		}
		lines = append(lines, s.line)
	}
	return Result{BestMove: c.bestMove, Ponder: c.ponder, Lines: lines}
}
