package search

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

const lateRookMate = "8/8/8/8/8/8/R3K3/7k w - - %d 80"

func TestMateScoresAreStoredFromTheNodeAndReadFromTheRoot(t *testing.T) {
	tests := []struct {
		score, ply, stored int
	}{
		{Mate - 7, 3, Mate - 4},
		{-Mate + 7, 3, -Mate + 4},
		{MateBound, 2, MateBound + 2},
		{-MateBound, 2, -MateBound - 2},
		{MateBound - 1, 5, MateBound - 1},
		{-MateBound + 1, 5, -MateBound + 1},
		{Draw, 9, Draw},
	}
	for _, tt := range tests {
		if got := toTable(tt.score, tt.ply); got != tt.stored || fromTable(got, tt.ply) != tt.score {
			t.Errorf("score %d at ply %d stores %d and reads back %d, want %d and the score",
				tt.score, tt.ply, got, fromTable(got, tt.ply), tt.stored)
		}
	}
}

func TestTableIsTrustedOnlyWellBeforeTheFiftyMoveRule(t *testing.T) {
	tests := []struct {
		name             string
		halfmove, stored int
		want             bool
	}{
		{"a score at clock 89", untrustedHalfmove - 1, 50, true},
		{"a score at clock 90", untrustedHalfmove, 50, false},
		{"a mate in 41 plies at clock 58", 58, Mate - 41, true},
		{"a mate in 41 plies at clock 59", 59, Mate - 41, true},
		{"a mate in 41 plies at clock 60", 60, Mate - 41, false},
		{"being mated in 30 plies at clock 70", 70, -Mate + 30, true},
		{"being mated in 30 plies at clock 71", 71, -Mate + 30, false},
	}
	for _, tt := range tests {
		if got := trustsTable(tt.halfmove, tt.stored); got != tt.want {
			t.Errorf("%s: trusted %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestBoundsCutOnlyOnTheirSideOfTheWindow(t *testing.T) {
	const alpha, beta = 10, 20
	tests := []struct {
		b     bound
		score int
		want  bool
	}{
		{exactBound, 15, true},
		{lowerBound, beta, true},
		{lowerBound, beta - 1, false},
		{upperBound, alpha, true},
		{upperBound, alpha + 1, false},
		{noBound, alpha, false},
		{noBound, beta, false},
	}
	for _, tt := range tests {
		if got := boundCuts(tt.b, tt.score, alpha, beta); got != tt.want {
			t.Errorf("bound %b scoring %d in (%d, %d): cut %v, want %v", tt.b, tt.score, alpha, beta, got, tt.want)
		}
	}
	for _, tt := range []struct {
		best int
		want bound
	}{{alpha, upperBound}, {alpha + 1, exactBound}, {beta - 1, exactBound}, {beta, lowerBound}} {
		if got := boundOf(tt.best, alpha, beta); got != tt.want {
			t.Errorf("best %d in (%d, %d) is bound %b, want %b", tt.best, alpha, beta, got, tt.want)
		}
	}
}

func TestAMateBeyondTheFiftyMoveRuleScoresADrawEvenFromTheTable(t *testing.T) {
	late := searchTo(t, fmt.Sprintf(lateRookMate, 95), "", 5)
	if late.Best.String() != "e2f2" || late.Score != Mate-5 {
		t.Fatalf("at clock 95: best %v scoring %d, want e2f2 scoring %d", late.Best, late.Score, Mate-5)
	}
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	solved := positionAfter(t, fmt.Sprintf(lateRookMate, 0), "")
	s.Search(&solved, &Limits{Depth: 9, Nodes: NoNodeLimit})
	for _, depth := range []int{5, 9} {
		tooLate := positionAfter(t, fmt.Sprintf(lateRookMate, 96), "")
		if got := s.Search(&tooLate, &Limits{Depth: depth, Nodes: NoNodeLimit}); got.Score != Draw {
			t.Fatalf("at clock 96, after the table holds the mate, depth %d scores %d, want a draw", depth, got.Score)
		}
	}
}

func TestMateDistancesStayExactAsTheGameMovesOnWithOneTable(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	fen := fmt.Sprintf(lateRookMate, 0)
	for _, tt := range []struct {
		moves string
		mate  int
	}{{"", 3}, {"e2f2 h1h2", 2}, {"e2f2 h1h2 a2a3 h2h1", 1}} {
		p := positionAfter(t, fen, tt.moves)
		got := s.Search(&p, &Limits{Depth: 9, Nodes: NoNodeLimit})
		if moves, mate := MateIn(got.Score); !mate || moves != tt.mate {
			t.Fatalf("after %q: score %d, mate in %d (%v), want mate in %d", tt.moves, got.Score, moves, mate, tt.mate)
		}
	}
}

func TestTableNeverHidesAThreefoldRepetition(t *testing.T) {
	var reports []depthReport
	s := newReportingSearcher(&reports)
	reportsTo(t, s, &reports, "4k3/8/8/8/8/8/3Q4/4K3 w - - 7 5", "", 1)
	if reports[0].best != "d2d4" {
		t.Fatalf("alone, the position plays %s, want d2d4", reports[0].best)
	}
	const depth = 8
	reportsTo(t, s, &reports, "4k3/8/8/8/3Q4/8/8/4K3 b - - 0 1", "e8f8 d4d2 f8e8 d2d4 e8f8 d4d2 f8e8", depth)
	if len(reports) != depth || slices.ContainsFunc(reports, func(r depthReport) bool { return r.best == "d2d4" }) {
		t.Fatalf("reports %v, want %d depths none of which plays the threefold d2d4", reports, depth)
	}
}

func TestPerpetualCheckScoresADrawAtEveryDepthWithOneTable(t *testing.T) {
	const first, last = 5, 12
	var reports []depthReport
	s := newReportingSearcher(&reports)
	reportsTo(t, s, &reports, "5r1k/8/6Q1/8/8/3K4/1p6/q7 w - - 0 1", "", last)
	for i, r := range reports[first-1:] {
		if r.score != Draw {
			t.Fatalf("depth %d: best %s scoring %d, want a draw", first+i, r.best, r.score)
		}
	}
}

func TestFine70IsWonWithinItsNodeBudget(t *testing.T) {
	const budget, winning = 2_500_000, 250
	s := NewSearcher(ignoreInfo, time.Now, DefaultHashMB)
	p := positionAfter(t, "8/k7/3p4/p2P1p2/P2P1P2/8/8/K7 w - - 0 1", "")
	if got := s.Search(&p, &Limits{Depth: MaxPly, Nodes: budget}); got.Best.String() != "a1b1" || got.Score < winning {
		t.Fatalf("best %v scoring %d at depth %d, want a1b1 scoring at least %d within %d nodes",
			got.Best, got.Score, got.Depth, winning, budget)
	}
}

func TestTableMovesReplayAsCastlingAndUnderpromotion(t *testing.T) {
	const deepest = 7
	var reports []depthReport
	s := newReportingSearcher(&reports)
	for _, tt := range []struct{ fen, move string }{
		{"7k/6pp/4N3/8/1n6/8/8/1B2K2R w K - 0 1", "e1g1"},
		{"8/6P1/8/8/8/8/2K5/k7 w - - 0 1", "g7g8r"},
	} {
		reportsTo(t, s, &reports, tt.fen, "", deepest)
		for i, r := range reports[2:] {
			if r.best != tt.move || r.score != Mate-3 {
				t.Fatalf("%q depth %d: best %s scoring %d, want %s scoring %d", tt.fen, i+3, r.best, r.score,
					tt.move, Mate-3)
			}
		}
	}
}

func TestSearchStoresTheRootWithItsBestMoveAndExactScore(t *testing.T) {
	const depth = 4
	for _, fen := range suiteFENs {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		p := positionAfter(t, fen, "")
		got := s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
		r := s.tt.probe(p.Key())
		stored := fromTable(r.score(), 0)
		if r.move() != got.Best || r.depth() != depth || r.bound() != exactBound || stored != got.Score {
			t.Fatalf("%q: stored %v at depth %d, bound %b, scoring %d; want %v at depth %d, exact, scoring %d",
				fen, r.move(), r.depth(), r.bound(), r.score(), got.Best, depth, got.Score)
		}
	}
}

func TestPerpetualThroughGameHistoryScoresADrawWithAPoisonedTable(t *testing.T) {
	const fen, history, first, last = "5r1k/8/6Q1/8/8/3K4/1p6/q7 w - - 0 1", "g6h6 h8g8", 5, 12
	var reports []depthReport
	s := newReportingSearcher(&reports)
	reportsTo(t, s, &reports, fen, "", first-1)
	if reports[first-2].score >= Draw {
		t.Fatalf("before the repetition is visible the start scores %d, want it stored as lost", reports[first-2].score)
	}
	reportsTo(t, s, &reports, fen, history, last)
	for i, r := range reports[first-1:] {
		if r.score != Draw {
			t.Fatalf("after %s, depth %d: best %s scoring %d, want a draw", history, first+i, r.best, r.score)
		}
	}
}

func TestAMateKeepsItsExactDistanceAsTheClockRisesWithOneTable(t *testing.T) {
	const depth = 6
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for _, tt := range []struct{ halfmove, want int }{
		{0, Mate - 5}, {50, Mate - 5}, {80, Mate - 5}, {90, Mate - 5}, {94, Mate - 5}, {95, Mate - 5}, {96, Draw},
	} {
		p := positionAfter(t, fmt.Sprintf(lateRookMate, tt.halfmove), "")
		if got := s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit}); got.Score != tt.want {
			t.Fatalf("at clock %d: score %d, want %d", tt.halfmove, got.Score, tt.want)
		}
	}
}

func TestAWonScoreFallsWithTheClockAndTheTableAgreesFromClock90(t *testing.T) {
	warm := NewSearcher(ignoreInfo, time.Now, testHashMB)
	previous := Infinity
	for _, halfmove := range []int{0, 40, 80, 90} {
		cold, kept := coldAndWarmRookEnding(t, warm, halfmove)
		t.Logf("clock %d: cold %d, warm %d, warm - cold %d", halfmove, cold, kept, kept-cold)
		if cold >= previous || cold <= 0 {
			t.Fatalf("at clock %d: cold score %d, want 0 < score < %d", halfmove, cold, previous)
		}
		if halfmove >= untrustedHalfmove && kept != cold {
			t.Fatalf("at clock %d: warm score %d, want the cold score %d", halfmove, kept, cold)
		}
		previous = cold
	}
	if cold, kept := coldAndWarmRookEnding(t, warm, 95); cold != Draw || kept != Draw {
		t.Fatalf("at clock 95, with no mate before the fifty-move rule: cold %d, warm %d, want draws", cold, kept)
	}
}

func coldAndWarmRookEnding(t *testing.T, warm *Searcher, halfmove int) (int, int) {
	t.Helper()
	const (
		rookEnding = "8/8/8/3k4/8/8/8/R3K3 w - - %d 1"
		depth      = 6
	)
	p := positionAfter(t, fmt.Sprintf(rookEnding, halfmove), "")
	limits := Limits{Depth: depth, Nodes: NoNodeLimit}
	cold := NewSearcher(ignoreInfo, time.Now, testHashMB).Search(&p, &limits).Score
	return cold, warm.Search(&p, &limits).Score
}
