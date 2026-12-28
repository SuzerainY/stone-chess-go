package search

import (
	"slices"
	"testing"
	"time"
)

var mateSuite = []struct {
	id, fen string
	moves   int
	first   []string
}{
	{"m1-01", "6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1", 1, []string{"a1a8"}},
	{"m1-02", "6rk/6pp/8/6N1/8/8/8/6K1 w - - 0 1", 1, []string{"g5f7"}},
	{"m1-03", "6bn/5Ppk/6pp/8/8/8/8/K7 w - - 0 1", 1, []string{"f7f8n"}},
	{"m1-04", "3rkr2/5p2/1N6/3pP3/8/8/8/4R2K w - d6 0 1", 1, []string{"e5d6"}},
	{"m1-05", "8/8/8/8/8/4N3/3PPP1p/R3K2k w Q - 0 1", 1, []string{"e1c1"}},
	{"m1-06", "7k/8/5K2/8/8/8/8/6Q1 w - - 0 1", 1, []string{"g1g7"}},
	{"m1-07", "r5k1/8/8/8/8/8/5PPP/6K1 b - - 0 1", 1, []string{"a8a1"}},
	{"m1-08", "6k1/8/8/8/6n1/8/6PP/6RK b - - 0 1", 1, []string{"g4f2"}},
	{"m1-09", "4k2r/3ppppp/8/8/8/8/5PPP/R5K1 w k - 0 1", 1, []string{"a1a8"}},
	{"m1-10", "6N1/8/R7/7k/5P1p/5P2/6P1/K7 w - - 0 1", 1, []string{"a6h6"}},
	{"m1-11", "k7/8/8/6PP/r3pP1K/7P/8/5n2 b - f3 0 1", 1, []string{"e4f3"}},
	{"m1-12", "rnbq1bnr/ppppkppp/8/4p2Q/4P3/8/PPPP1PPP/RNB1KBNR w KQ - 2 3", 1, []string{"h5e5"}},
	{"m1-13", "rnb1kbnr/pppp1ppp/8/4p3/4P2q/P7/1PPPKPPP/RNBQ1BNR b kq - 1 3", 1, []string{"h4e4"}},
	{"m2-01", "3qr1k1/5ppp/8/8/8/8/4QPPP/4R1K1 w - - 0 1", 2, []string{"e2e8"}},
	{"m2-02", "4r1k1/4qppp/8/8/8/8/5PPP/3QR1K1 b - - 0 1", 2, []string{"e7e1"}},
	{"m2-03", "3r3k/6pp/7N/8/2Q5/8/6PP/6K1 w - - 0 1", 2, []string{"c4g8"}},
	{"m2-04", "3k4/8/4K3/8/8/8/8/7R w - - 0 1", 2, []string{"h1c1"}},
	{"m2-05", "7k/8/5K2/8/8/8/8/1Q6 w - - 0 1", 2, []string{"b1g1", "b1b7", "f6g6"}},
	{"m2-06", "7k/8/1P4K1/8/8/8/8/8 w - - 0 1", 2, []string{"b6b7"}},
	{"m2-07", "8/5KPk/8/8/8/8/8/8 w - - 0 1", 2, []string{"g7g8q"}},
	{"m2-08", "1k6/8/2K5/8/8/8/8/7R w - - 0 1", 2, []string{"h1a1"}},
	{"m2-09", "k7/8/8/2K5/8/8/8/7R w - - 0 1", 2, []string{"c5b6"}},
	{"m2-10", "7k/6pp/4N3/8/1n6/8/8/1B2K2R w K - 0 1", 2, []string{"e1g1"}},
	{"m2-11", "5rk1/5p1p/5Pp1/8/8/8/3Q2PP/6K1 w - - 0 1", 2, []string{"d2h6"}},
	{"m2-12", "2kr4/pp1n4/2p5/8/4QB2/3B4/PPP2PPP/R3K2R w KQ - 0 1", 2, []string{"e4c6"}},
	{"m2-13", "r3k2r/ppp2ppp/3b4/4qb2/8/2P5/PP1N4/2KR4 b kq - 0 1", 2, []string{"e5c3"}},
	{"m2-14", "8/6P1/8/8/8/8/2K5/k7 w - - 0 1", 2, []string{"g7g8r"}},
	{"m3-01", "5rk1/5Npp/8/8/2Q5/8/6PP/6K1 w - - 0 1", 3, []string{"f7h6"}},
	{"m3-02", "6k1/6pp/8/2q5/8/8/5nPP/5RK1 b - - 0 1", 3, []string{"f2h3"}},
	{"m3-03", "8/8/8/8/8/1k6/3K4/7q b - - 0 1", 3, []string{"h1e4"}},
	{"m3-04", "8/8/3K4/k7/8/8/4R3/8 w - - 0 1", 3, []string{"d6c5"}},
	{"m3-05", "5rk1/p4ppp/8/1pPN4/8/3QR3/5PPP/6K1 w - b6 0 1", 3, []string{"d5e7"}},
	{"m3-06", "4k2r/5ppp/3qr3/8/3n4/8/5PPP/5RK1 b k - 0 1", 3, []string{"d4e2"}},
	{"m3-07", "8/4k3/2Q3K1/8/8/8/8/8 w - - 0 1", 3, []string{"c6d5"}},
	{"m3-08", "8/8/8/8/8/8/R3K3/7k w - - 0 1", 3, []string{"e2f2"}},
}

type depthReport struct {
	score int
	best  string
}

func reportsTo(t *testing.T, s *Searcher, reports *[]depthReport, fen, moves string, depth int) {
	t.Helper()
	*reports = (*reports)[:0]
	p := positionAfter(t, fen, moves)
	s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
}

func newReportingSearcher(reports *[]depthReport) *Searcher {
	return NewSearcher(func(info Info) {
		*reports = append(*reports, depthReport{info.Score, info.PV[0].String()})
	}, time.Now, testHashMB)
}

func mateDepths(moves int) (int, int) {
	return 2*moves - 1, mateExactDepth(moves)
}

func firstExactDepth(reports []depthReport, want int, first []string) int {
	for i, r := range reports {
		if r.score == want && slices.Contains(first, r.best) {
			return i + 1
		}
	}
	return 0
}

func TestMateInNIsExactByTwoNPlusTheDeepestForwardPruningPlusOneAndStaysExactWithOneTable(t *testing.T) {
	var reports []depthReport
	s := newReportingSearcher(&reports)
	for _, row := range mateSuite {
		found, latest := mateDepths(row.moves)
		reportsTo(t, s, &reports, row.fen, "", latest)
		exactFrom := firstExactDepth(reports, Mate-found, row.first)
		for i, r := range reports {
			depth := i + 1
			exact := r.score == Mate-found && slices.Contains(row.first, r.best)
			if r.score > Mate-found || exactFrom == 0 || depth > exactFrom && !exact {
				t.Fatalf("%s depth %d: best %s scoring %d, want mate in %d by one of %v by depth %d, "+
					"never sooner, and kept once found", row.id, depth, r.best, r.score, row.moves, row.first, latest)
			}
		}
	}
}

func firstProvenMateDepth(t *testing.T, fen string, depth int) int {
	t.Helper()
	var s *Searcher
	proven := 0
	p := positionAfter(t, fen, "")
	s = NewSearcher(func(info Info) {
		if proven == 0 && s.provenMate(&p, info.Score) {
			proven = info.Depth
			s.Stop()
		}
	}, time.Now, testHashMB)
	s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
	return proven
}

func timedMateStop(moves, proven int) int {
	if moves == 1 {
		return proven
	}
	return max(proven, mateExactDepth(moves))
}

func TestTimedSearchesStopOnEveryMateOfTheSuiteOnceNoShorterMateCanHide(t *testing.T) {
	for _, row := range mateSuite {
		found, latest := mateDepths(row.moves)
		proven := firstProvenMateDepth(t, row.fen, latest)
		got := searchOnNodeClock(t, row.fen, moveTimeLimits(time.Hour, clockBase))
		exact := got.Score == Mate-found && slices.Contains(row.first, got.Best.String())
		if want := timedMateStop(row.moves, proven); proven == 0 || got.Depth != want || !exact {
			t.Errorf("%s: a timed search stops at depth %d, %v scoring %d; want depth %d, the first proven mate "+
				"at depth %d or depth %d if later, one of %v, mate in %d", row.id, got.Depth, got.Best, got.Score,
				want, proven, latest, row.first, row.moves)
		}
	}
}

func TestOnlyAMateInOneOrAMateAtItsExactDepthIsTrustedToBeTheShortest(t *testing.T) {
	for _, c := range []struct {
		score, depth int
		want         bool
	}{
		{Mate - 1, 1, true},
		{Mate - 3, mateExactDepth(2) - 1, false},
		{Mate - 3, mateExactDepth(2), true},
		{Mate - 9, 8, false},
		{Mate - 9, mateExactDepth(5), true},
		{MateBound - 1, MaxPly, false},
		{-Mate + 2, MaxPly, false},
	} {
		if got := noShorterMateHides(c.score, c.depth); got != c.want {
			t.Errorf("score %d at depth %d: no shorter mate hides %v, want %v", c.score, c.depth, got, c.want)
		}
	}
}
