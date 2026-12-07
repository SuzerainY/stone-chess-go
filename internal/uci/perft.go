package uci

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/bench"
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	perftToken     = "perft"
	leavesToken    = "leaves"
	perftDepthBits = 8
)

var errPerftArgs = errors.New("want go perft <depth 0-255> [leaves]")

type perftCounter func(*board.Position, uint) uint64

type rootCount struct {
	move  chess.Move
	nodes uint64
}

func (e *Engine) goCommand(args []string) {
	if len(args) > 0 && args[0] == perftToken {
		e.perft(args[1:])
		return
	}
	e.send("bestmove 0000")
}

func (e *Engine) perft(args []string) {
	depth, count, err := parsePerftArgs(args)
	if err != nil {
		e.send("info string go perft rejected: " + err.Error())
		return
	}
	start := time.Now()
	roots, total := divide(&e.pos, depth, count)
	r := bench.Result{Nodes: total, Elapsed: time.Since(start)}
	e.send(append(divideLines(roots), "",
		fmt.Sprintf("Nodes searched: %d", r.Nodes),
		fmt.Sprintf("Time: %d ms", r.Elapsed.Milliseconds()),
		fmt.Sprintf("NPS: %d", r.NPS()),
	)...)
}

func parsePerftArgs(args []string) (uint, perftCounter, error) {
	if len(args) == 0 {
		return 0, nil, fmt.Errorf("no depth: %w", errPerftArgs)
	}
	depth, err := strconv.ParseUint(args[0], 10, perftDepthBits)
	if err != nil {
		return 0, nil, fmt.Errorf("depth %q: %w: %w", args[0], errPerftArgs, err)
	}
	count, err := perftMode(args[1:])
	return uint(depth), count, err
}

func perftMode(args []string) (perftCounter, error) {
	switch {
	case len(args) == 0:
		return (*board.Position).Perft, nil
	case slices.Equal(args, []string{leavesToken}):
		return perftMakeLeaves, nil
	default:
		return nil, fmt.Errorf("mode %q: %w", strings.Join(args, " "), errPerftArgs)
	}
}

func perftMakeLeaves(p *board.Position, depth uint) uint64 {
	nodes, _ := p.PerftMakeLeaves(depth)
	return nodes
}

func divide(p *board.Position, depth uint, count perftCounter) ([]rootCount, uint64) {
	if depth == 0 {
		return nil, count(p, 0)
	}
	var list board.MoveList
	p.GenerateLegal(&list)
	roots := make([]rootCount, 0, list.Len())
	var total uint64
	for _, m := range list.Moves() {
		u := p.Make(m)
		nodes := count(p, depth-1)
		p.Unmake(m, u)
		roots = append(roots, rootCount{m, nodes})
		total += nodes
	}
	return roots, total
}

func divideLines(roots []rootCount) []string {
	lines := make([]string, len(roots))
	for i, r := range roots {
		lines[i] = fmt.Sprintf("%v: %d", r.move, r.nodes)
	}
	slices.Sort(lines)
	return lines
}
