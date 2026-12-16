package uci

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	ms         = time.Millisecond
	noNodes    = math.MaxInt64
	largestDur = time.Duration(maxMillis) * time.Millisecond
)

func untimed(depth int, nodes uint64) search.Limits {
	return search.Limits{Depth: depth, Nodes: nodes}
}

func clocked(tc search.TimeControl) search.Limits {
	return search.Limits{Depth: search.MaxPly, Nodes: noNodes, Time: tc}
}

func suddenDeath(left time.Duration) search.Limits {
	return clocked(search.TimeControl{Mode: search.Clock, Left: left})
}

func withIncrement(left, increment time.Duration) search.Limits {
	return clocked(search.TimeControl{Mode: search.Increment, Left: left, Increment: increment})
}

func forMoves(movesToGo int, left, increment time.Duration) search.Limits {
	return clocked(search.TimeControl{Mode: search.Clock, Left: left, Increment: increment, MovesToGo: movesToGo})
}

func moveTime(t, left time.Duration) search.Limits {
	tc := search.TimeControl{Mode: search.MoveTime, MoveTime: t, Left: left}
	return search.Limits{Depth: search.MaxPly, Nodes: noNodes, Time: tc}
}

func infiniteWithClock(left time.Duration) search.Limits {
	return search.Limits{Depth: search.MaxPly, Nodes: noNodes, Time: search.TimeControl{Left: left}}
}

func TestGoArgumentsBecomeLimits(t *testing.T) {
	tests := []struct {
		args     string
		side     chess.Color
		want     search.Limits
		infinite bool
	}{
		{"", chess.White, untimed(search.MaxPly, noNodes), false},
		{"infinite", chess.White, untimed(search.MaxPly, noNodes), true},
		{"infinite wtime 1000", chess.White, infiniteWithClock(time.Second), true},
		{"wtime 60000 btime 30000 winc 1000 binc 500", chess.White, withIncrement(time.Minute, time.Second), false},
		{"wtime 60000 btime 30000 winc 1000 binc 500", chess.Black, withIncrement(30*time.Second, 500*ms), false},
		{"btime 1000", chess.White, suddenDeath(0), false},
		{"wtime -500 winc -20", chess.White, suddenDeath(-500 * ms), false},
		{"wtime 9223372036854775807", chess.White, suddenDeath(largestDur), false},
		{"wtime -9223372036854775808", chess.White, suddenDeath(-largestDur), false},
		{"wtime 1000 movestogo 40", chess.White, forMoves(40, time.Second, 0), false},
		{"wtime 1000 movestogo -3", chess.White, suddenDeath(time.Second), false},
		{"wtime 1000 movestogo 9223372036854775807", chess.White, forMoves(maxMovesToGo, time.Second, 0), false},
		{"wtime 1000 binc 500", chess.White, suddenDeath(time.Second), false},
		{"wtime 1000 winc 500 movestogo 40", chess.White, forMoves(40, time.Second, 500*ms), false},
		{"wtime 1000 winc 500 movestogo -3", chess.White, withIncrement(time.Second, 500*ms), false},
		{"movetime 500 wtime 1000", chess.White, moveTime(500*ms, time.Second), false},
		{"movetime -5", chess.White, moveTime(0, 0), false},
		{"depth 7", chess.White, untimed(7, noNodes), false},
		{"depth 0", chess.White, untimed(1, noNodes), false},
		{"depth -3", chess.White, untimed(1, noNodes), false},
		{"depth 500", chess.White, untimed(search.MaxPly, noNodes), false},
		{"nodes 1000", chess.White, untimed(search.MaxPly, 1000), false},
		{"nodes -5", chess.White, untimed(search.MaxPly, 0), false},
		{"depth 3 depth 4", chess.White, untimed(4, noNodes), false},
	}
	for _, tt := range tests {
		got, err := parseGo(strings.Fields(tt.args), tt.side)
		if err != nil || got.limits != tt.want || got.infinite != tt.infinite {
			t.Errorf("go %s (%v to move) = %+v, %v, want %+v, infinite %v",
				tt.args, tt.side, got, err, tt.want, tt.infinite)
		}
	}
}

func TestBadGoArgumentsAreRejected(t *testing.T) {
	tests := []struct {
		args string
		want error
	}{
		{"depth", errGoToken},
		{"wtime", errGoToken},
		{"ponder", errGoToken},
		{"searchmoves e2e4", errGoToken},
		{"mate 3", errGoToken},
		{"Depth 3", errGoToken},
		{"depth x", errGoValue},
		{"wtime 1.5", errGoValue},
		{"nodes 99999999999999999999", errGoValue},
		{"movetime 100 infinite depth", errGoToken},
	}
	for _, tt := range tests {
		if _, err := parseGo(strings.Fields(tt.args), chess.White); !errors.Is(err, tt.want) {
			t.Errorf("go %s = %v, want %v", tt.args, err, tt.want)
		}
	}
}
