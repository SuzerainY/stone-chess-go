package uci

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	infiniteToken = "infinite"
	maxMillis     = math.MaxInt64 / int64(time.Millisecond)
	maxMovesToGo  = math.MaxInt32
)

var (
	errGoToken = errors.New("want wtime, btime, winc, binc, movestogo, movetime, depth or nodes <integer>, or infinite")
	errGoValue = errors.New("want an integer")
)

type goRequest struct {
	limits   search.Limits
	infinite bool
}

type goFields struct {
	clock, increment               [chess.NumColors]int64
	movesToGo, moveTime            int64
	depth, nodes                   int64
	clockGiven, moveTimeGiven, inf bool
}

var goValueTokens = map[string]func(*goFields, int64){
	"wtime":     func(f *goFields, v int64) { f.clock[chess.White], f.clockGiven = v, true },
	"btime":     func(f *goFields, v int64) { f.clock[chess.Black], f.clockGiven = v, true },
	"winc":      func(f *goFields, v int64) { f.increment[chess.White] = v },
	"binc":      func(f *goFields, v int64) { f.increment[chess.Black] = v },
	"movestogo": func(f *goFields, v int64) { f.movesToGo = v },
	"movetime":  func(f *goFields, v int64) { f.moveTime, f.moveTimeGiven = v, true },
	"depth":     func(f *goFields, v int64) { f.depth = v },
	"nodes":     func(f *goFields, v int64) { f.nodes = v },
}

func parseGo(args []string, side chess.Color) (goRequest, error) {
	f := goFields{depth: search.MaxPly, nodes: math.MaxInt64}
	for len(args) > 0 {
		rest, err := f.parseToken(args)
		if err != nil {
			return goRequest{}, err
		}
		args = rest
	}
	return f.request(side), nil
}

func (f *goFields) parseToken(args []string) ([]string, error) {
	if args[0] == infiniteToken {
		f.inf = true
		return args[1:], nil
	}
	set, known := goValueTokens[args[0]]
	if !known || len(args) < 2 {
		return nil, fmt.Errorf("%q: %w", args[0], errGoToken)
	}
	v, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%s %q: %w", args[0], args[1], errGoValue)
	}
	set(f, v)
	return args[2:], nil
}

func (f *goFields) request(side chess.Color) goRequest {
	limits := search.Limits{
		Depth: int(min(max(f.depth, 1), search.MaxPly)),
		Nodes: uint64(max(f.nodes, 0)),
		Time: search.TimeControl{
			Mode:      f.mode(side),
			Left:      milliseconds(f.clock[side]),
			Increment: milliseconds(max(f.increment[side], 0)),
			MovesToGo: int(min(max(f.movesToGo, 0), maxMovesToGo)),
			MoveTime:  milliseconds(max(f.moveTime, 0)),
		},
	}
	return goRequest{limits: limits, infinite: f.inf}
}

func (f *goFields) mode(side chess.Color) search.TimeMode {
	switch {
	case f.inf:
		return search.Untimed
	case f.moveTimeGiven:
		return search.MoveTime
	case f.clockGiven:
		return f.clockMode(side)
	default:
		return search.Untimed
	}
}

func (f *goFields) clockMode(side chess.Color) search.TimeMode {
	switch {
	case f.movesToGo > 0:
		return search.MovesToGo
	case f.increment[side] > 0:
		return search.Increment
	default:
		return search.SuddenDeath
	}
}

func milliseconds(ms int64) time.Duration {
	return time.Duration(min(max(ms, -maxMillis), maxMillis)) * time.Millisecond
}
