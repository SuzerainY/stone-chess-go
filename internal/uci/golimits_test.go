package uci

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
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

const (
	firstClockRead   = time.Millisecond
	cappedDepth      = 3
	hangingQueenFEN  = "4k3/8/3p4/4p3/3Q4/8/8/4K3 w - - 0 1"
	oneLegalMoveFEN  = "7k/8/8/8/8/8/6q1/7K w - - 0 1"
	negativeClock    = "wtime -50"
	mostNegative     = "wtime -9223372036854"
	mostPositive     = "wtime 9223372036854"
	normalClock      = "wtime 60000"
	positionCommand  = "position fen "
	depthCapArgument = " depth 3"
)

func depthsSearched(lines []string) int {
	depths := 0
	for _, l := range lines {
		if strings.HasPrefix(l, "info depth") {
			depths++
		}
	}
	return depths
}

func searchClock(t *testing.T, fen, clock string) []string {
	t.Helper()
	return searchWithClock(t, firstClockRead, positionCommand+fen, "go "+clock+depthCapArgument)
}

func TestANegativeOrEmptyClockSearchesOneDepthAndMoves(t *testing.T) {
	for _, clock := range []string{
		negativeClock, negativeClock + " winc 2000", negativeClock + " movestogo 10",
		negativeClock + " winc 2000 movestogo 10", "wtime 0", "wtime 0 winc 2000", mostNegative,
		mostNegative + " winc 2000", "wtime -9223372036854775808",
	} {
		got := searchClock(t, startFEN, clock)
		if depthsSearched(got) != 1 || !slices.Contains(legalTexts(t, startFEN), bestmoveOf(t, got)) {
			t.Errorf("go %s: output %q, want one depth and a legal move", clock, got)
		}
	}
}

func TestAClockSearchesDeeperWhenItHasTime(t *testing.T) {
	clocks := []string{normalClock, normalClock + " btime -50", mostPositive, mostPositive + " winc 9223372036854"}
	for _, clock := range clocks {
		if got := searchClock(t, startFEN, clock); depthsSearched(got) != cappedDepth {
			t.Errorf("go %s: output %q, want all %d depths", clock, got, cappedDepth)
		}
	}
}

func TestANegativeClockStillPlaysAMateInOne(t *testing.T) {
	for _, clock := range []string{negativeClock, negativeClock + " winc 2000", mostNegative} {
		if got := bestmoveOf(t, searchClock(t, mateInOneFEN, clock)); got != "a1a8" {
			t.Errorf("go %s: bestmove %s, want the mate a1a8", clock, got)
		}
	}
}

func TestANegativeClockDoesNotLeaveTheQueenHanging(t *testing.T) {
	for _, clock := range []string{negativeClock, negativeClock + " winc 2000", mostNegative} {
		move := bestmoveOf(t, searchClock(t, hangingQueenFEN, clock))
		if !strings.HasPrefix(move, "d4") || queenCanBeTaken(t, hangingQueenFEN, move) {
			t.Errorf("go %s: bestmove %s leaves the queen to be taken", clock, move)
		}
	}
}

func queenCanBeTaken(t *testing.T, fen, move string) bool {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	var legal board.MoveList
	p.GenerateLegal(&legal)
	i := slices.IndexFunc(legal.Moves(), func(m chess.Move) bool { return m.String() == move })
	if i < 0 {
		t.Fatalf("%s is not legal in %s", move, fen)
	}
	m := legal.Moves()[i]
	p.Make(m)
	var replies board.MoveList
	p.GenerateLegal(&replies)
	return slices.ContainsFunc(replies.Moves(), func(r chess.Move) bool { return r.To() == m.To() })
}

func TestOneLegalMoveIsPlayedAfterOneDepthWhateverTheClock(t *testing.T) {
	for _, clock := range []string{negativeClock, normalClock, mostNegative, mostPositive + " winc 9223372036854"} {
		got := searchClock(t, oneLegalMoveFEN, clock)
		if depthsSearched(got) != 1 || bestmoveOf(t, got) != "h1g2" {
			t.Errorf("go %s: output %q, want h1g2 after one depth", clock, got)
		}
	}
}

func TestAMoveTimeAtEveryExtremeSearchesAsLongAsItGives(t *testing.T) {
	tests := []struct {
		moveTime string
		depths   int
	}{
		{"-50", 1}, {"0", 1}, {"-9223372036854775808", 1}, {"9223372036854775807", cappedDepth},
	}
	for _, tt := range tests {
		got := searchClock(t, startFEN, "movetime "+tt.moveTime)
		if depthsSearched(got) != tt.depths || !slices.Contains(legalTexts(t, startFEN), bestmoveOf(t, got)) {
			t.Errorf("go movetime %s: output %q, want %d depths and a legal move", tt.moveTime, got, tt.depths)
		}
	}
}
