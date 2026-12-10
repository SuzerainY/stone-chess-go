package uciclient

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Position struct {
	FEN   string
	Moves []string
}

type limitKind uint8

const (
	nodesLimit limitKind = iota
	depthLimit
	limitKinds
)

var limitWords = [limitKinds]string{nodesLimit: "nodes", depthLimit: "depth"}

type Limit struct {
	kind    limitKind
	n       uint64
	nodeCap uint64
	moves   []string
}

func Nodes(n uint64) Limit {
	return Limit{kind: nodesLimit, n: n}
}

func Depth(d uint) Limit {
	return Limit{kind: depthLimit, n: uint64(d)}
}

func DepthAndNodes(d uint, nodes uint64) Limit {
	return Limit{kind: depthLimit, n: uint64(d), nodeCap: nodes}
}

func (l Limit) SearchMoves(moves ...string) Limit {
	l.moves = slices.Clone(moves)
	return l
}

type Result struct {
	BestMove string
	Ponder   string
	Lines    []Line
}

func (p Position) command() string {
	if len(p.Moves) == 0 {
		return "position fen " + p.FEN
	}
	return "position fen " + p.FEN + " moves " + strings.Join(p.Moves, " ")
}

func (l Limit) command() string {
	limit := "go " + limitWords[l.kind] + " " + strconv.FormatUint(l.n, 10)
	return limit + nodeCapText(l.nodeCap) + searchMovesText(l.moves)
}

func nodeCapText(nodes uint64) string {
	if nodes == 0 {
		return ""
	}
	return " nodes " + strconv.FormatUint(nodes, 10)
}

func searchMovesText(moves []string) string {
	if len(moves) == 0 {
		return ""
	}
	return " searchmoves " + strings.Join(moves, " ")
}

func (e *Engine) Search(ctx context.Context, pos Position, lim Limit) (Result, error) {
	if err := e.usable(); err != nil {
		return Result{}, fmt.Errorf("search %q: %w", pos.FEN, err)
	}
	r, err := e.search(ctx, pos, lim)
	if err != nil {
		return Result{}, fmt.Errorf("search %q: %w", pos.FEN, err)
	}
	return r, nil
}

func (e *Engine) search(ctx context.Context, pos Position, lim Limit) (Result, error) {
	if err := e.send(pos.command()); err != nil {
		return Result{}, err
	}
	if err := e.send(lim.command()); err != nil {
		return Result{}, err
	}
	var c collector
	for {
		line, err := e.next(ctx)
		if err != nil {
			return Result{}, err
		}
		finished, err := c.read(line)
		if err != nil {
			return Result{}, e.fail(err)
		}
		if finished {
			return c.result(), nil
		}
	}
}

func (e *Engine) NewGame(ctx context.Context) error {
	if err := e.usable(); err != nil {
		return fmt.Errorf("new game: %w", err)
	}
	if err := e.command(ctx, "ucinewgame"); err != nil {
		return fmt.Errorf("new game: %w", err)
	}
	return nil
}

func (e *Engine) command(ctx context.Context, command string) error {
	if err := e.send(command); err != nil {
		return err
	}
	if err := e.send("isready"); err != nil {
		return err
	}
	for {
		line, err := e.next(ctx)
		if err != nil {
			return err
		}
		if strings.TrimSpace(line) == "readyok" {
			return nil
		}
	}
}
