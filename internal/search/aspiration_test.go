package search

import (
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type bounds struct{ alpha, beta int }

func windowsTried(centre int, scores []int) []bounds {
	w := window{rules: &aspirationWindows, centre: centre}
	tried := []bounds{{w.alpha(), w.beta()}}
	for _, score := range scores {
		if w.holds(score) {
			return tried
		}
		w.widen(score)
		tried = append(tried, bounds{w.alpha(), w.beta()})
	}
	return tried
}

func TestAFailWidensOnlyItsOwnSideFromTheSameCentre(t *testing.T) {
	tests := []struct {
		name   string
		centre int
		scores []int
		want   []bounds
	}{
		{"one point inside the low edge", 50, []int{21}, []bounds{{20, 80}}},
		{"one point inside the high edge", 50, []int{79}, []bounds{{20, 80}}},
		{"on the low edge", 50, []int{20, 0}, []bounds{{20, 80}, {-70, 80}}},
		{"on the high edge", 50, []int{80, 100}, []bounds{{20, 80}, {20, 170}}},
		{"low twice", 0, []int{-40, -120, -900}, []bounds{{-30, 30}, {-120, 30}, {-Infinity, 30}}},
		{"high twice", 0, []int{40, 120, 900}, []bounds{{-30, 30}, {-30, 120}, {-30, Infinity}}},
		{"low beyond the second window", 0, []int{-120, -500}, []bounds{{-30, 30}, {-Infinity, 30}}},
		{"high beyond the second window", 0, []int{120, 500}, []bounds{{-30, 30}, {-30, Infinity}}},
		{"one point short of the second edge", 0, []int{119, 0}, []bounds{{-30, 30}, {-30, 120}}},
		{"high then low", 0, []int{35, -35, 0}, []bounds{{-30, 30}, {-30, 120}, {-120, 120}}},
		{"low then high", 0, []int{-35, 35, 0}, []bounds{{-30, 30}, {-120, 30}, {-120, 120}}},
		{"a mate found", 0, []int{Mate - 5, Mate - 5}, []bounds{{-30, 30}, {-30, Infinity}}},
		{"being mated", 0, []int{-Mate + 4, -Mate + 4}, []bounds{{-30, 30}, {-Infinity, 30}}},
		{
			"every step of both sides", 0,
			[]int{-30, 30, -120, 120, 0},
			[]bounds{{-30, 30}, {-120, 30}, {-120, 120}, {-Infinity, 120}, {-Infinity, Infinity}},
		},
	}
	for _, tt := range tests {
		if got := windowsTried(tt.centre, tt.scores); !slices.Equal(got, tt.want) {
			t.Errorf("%s: around %d, scores %v are searched with %v, want %v",
				tt.name, tt.centre, tt.scores, got, tt.want)
		}
	}
}

func mostSearches(w window, scores []int) int {
	most := 1
	for _, score := range scores {
		if !w.holds(score) {
			wider := w
			wider.widen(score)
			most = max(most, 1+mostSearches(wider, scores))
		}
	}
	return most
}

func TestADepthTakesAtMostFiveSearchesWhateverTheScores(t *testing.T) {
	const most = 2*(WindowSteps-1) + 1
	for _, centre := range []int{0, 85, -700, MateBound - 1, -MateBound + 1} {
		scores := []int{-Mate, centre - 121, centre - 120, centre - 31, centre - 30, centre}
		scores = append(scores, centre+30, centre+31, centre+120, centre+121, Mate)
		if got := mostSearches(window{rules: &aspirationWindows, centre: centre}, scores); got != most {
			t.Errorf("around %d a depth can take %d searches, want at most, and here exactly, %d", centre, got, most)
		}
	}
}

func TestOnlyDepthsFromFiveAroundAScoreShortOfMateGetAWindow(t *testing.T) {
	tests := []struct {
		depth, last int
		want        bool
	}{
		{4, 0, false},
		{5, 0, true},
		{MaxPly, 0, true},
		{5, MateBound - 1, true},
		{5, MateBound, false},
		{5, -MateBound + 1, true},
		{5, -MateBound, false},
	}
	for _, tt := range tests {
		if got := aspirationWindows.narrows(tt.depth, tt.last); got != tt.want {
			t.Errorf("depth %d after a score of %d gets a window: %v, want %v", tt.depth, tt.last, got, tt.want)
		}
	}
}

func withTinyWindows(s *Searcher) {
	s.windows = &windowRules{firstDepth: 2, halfWidths: [WindowSteps]int{1, 8, openHalfWidth}}
}

func withTinyWindowsAndNoPruning(s *Searcher) {
	withoutPruning(s)
	withTinyWindows(s)
}

func TestScoresWithWindowsMatchPlainAlphaBetaWithoutPruning(t *testing.T) {
	leaves := NewSearcher(ignoreInfo, time.Now, testHashMB)
	var widenings Widenings
	for _, c := range pvsCases(t) {
		p := c.position
		var scores []int
		s := NewSearcher(func(info Info) { scores = append(scores, info.Score) }, time.Now, testHashMB)
		withTinyWindowsAndNoPruning(s)
		s.Search(&p, &Limits{Depth: c.deepest, Nodes: NoNodeLimit})
		for i, got := range scores {
			if want := plainAlphaBeta(leaves, &p, i+1, 0, i+1, -Infinity, Infinity); got != want {
				t.Fatalf("%q depth %d: windows score %d, plain alpha-beta %d", p.FEN(), i+1, got, want)
			}
		}
		counts := s.Widenings()
		widenings.Add(&counts)
	}
	for _, side := range []bounds{{1, 0}, {0, 1}, {2, 0}, {0, 2}} {
		if widenings.AtLeast(side.alpha, side.beta) == 0 {
			t.Errorf("no depth widened its window %d steps down and %d up: the test needs every fail",
				side.alpha, side.beta)
		}
	}
}

func TestPrincipalVariationIsWorthTheScoreAndReachesTheDepthWithWindows(t *testing.T) {
	principalVariationsAreWorthTheScoreAndReachTheDepth(t, withTinyWindowsAndNoPruning, pvsCases(t))
}

func searchedAndReady(t *testing.T, fen string, depth int) (*Searcher, *board.Position, Result) {
	t.Helper()
	p := positionAfter(t, fen, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	result := s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
	return s, &p, result
}

func firstMoveOfTheNextSearch(s *Searcher, p *board.Position, depth int) chess.Move {
	s.root(p, s.rootMoves.Moves(), depth, -Infinity, Infinity)
	return s.frameAt(0).order.searched(0)
}

func TestAFailedRootSearchIsStoredAsABound(t *testing.T) {
	const depth = 4
	s, p, last := searchedAndReady(t, suiteFENs[1], depth)
	tests := []struct {
		name        string
		alpha, beta int
		want        bound
	}{
		{"fail low", last.Score + 2*secondHalfWidth, Infinity, upperBound},
		{"fail high", -Infinity, last.Score - 2*secondHalfWidth, lowerBound},
		{"score inside the window", -Infinity, Infinity, exactBound},
	}
	for _, tt := range tests {
		score := s.root(p, s.rootMoves.Moves(), depth+1, tt.alpha, tt.beta)
		if r := s.tt.probe(p.Key()); r.bound() != tt.want || r.score() != score {
			t.Errorf("a %s at %d is stored as bound %d at %d, want bound %d",
				tt.name, score, r.bound(), r.score(), tt.want)
		}
	}
}

func TestTheSearchAfterAFailLowStartsWithTheLastDepthsBestMove(t *testing.T) {
	const depth = 4
	for _, fen := range suiteFENs {
		s, p, last := searchedAndReady(t, fen, depth)
		alpha := last.Score + 2*secondHalfWidth
		if score := s.root(p, s.rootMoves.Moves(), depth+1, alpha, Infinity); score > alpha {
			t.Fatalf("%q scores %d: the test needs a fail low at %d", fen, score, alpha)
		}
		if first := firstMoveOfTheNextSearch(s, p, depth+1); first != last.Best {
			t.Errorf("%q: after a fail low the next search starts with %v, want %v", fen, first, last.Best)
		}
	}
}

func TestTheSearchAfterAFailHighStartsWithTheMoveThatFailedHigh(t *testing.T) {
	const deepest = 5
	changed := 0
	for _, fen := range suiteFENs {
		for depth := 1; depth <= deepest; depth++ {
			s, p, last := searchedAndReady(t, fen, depth)
			beta := last.Score + 1
			if s.root(p, s.rootMoves.Moves(), depth+1, -Infinity, beta) < beta {
				continue
			}
			failedHigh := s.pv.line()[0]
			if failedHigh != last.Best {
				changed++
			}
			if first := firstMoveOfTheNextSearch(s, p, depth+1); first != failedHigh {
				t.Errorf("%q depth %d: after %v failed high the next search starts with %v",
					fen, depth+1, failedHigh, first)
			}
		}
	}
	if changed == 0 {
		t.Error("no move but the last depth's best failed high: the test needs one")
	}
}

func TestTheSearchAfterAFailHighThenAFailLowStartsWithTheFailedHighMoveThenTheLastDepthsBest(t *testing.T) {
	const deepest = 5
	changed := 0
	for _, fen := range suiteFENs {
		for depth := 1; depth <= deepest; depth++ {
			s, p, last := searchedAndReady(t, fen, depth)
			beta := last.Score + 1
			if s.root(p, s.rootMoves.Moves(), depth+1, -Infinity, beta) < beta || s.pv.line()[0] == last.Best {
				continue
			}
			changed++
			failedHigh, alpha := s.pv.line()[0], MateBound-1
			if score := s.root(p, s.rootMoves.Moves(), depth+1, alpha, Infinity); score > alpha {
				t.Fatalf("%q scores %d: the test needs a fail low at %d", fen, score, alpha)
			}
			first := firstMoveOfTheNextSearch(s, p, depth+1)
			if second := s.frameAt(0).order.searched(1); first != failedHigh || second != last.Best {
				t.Errorf("%q depth %d: the next search starts with %v and %v, want %v, which failed high, and %v",
					fen, depth+1, first, second, failedHigh, last.Best)
			}
		}
	}
	if changed == 0 {
		t.Error("no move but the last depth's best failed high: the test needs one")
	}
}

type failingDepth struct {
	name, fen string
	depth     int
	failsHigh bool
}

var perpetualFound = failingDepth{"a perpetual found", perpetualAgainstAnExtraQueenFEN, 7, true}

var failsWithALongSecondSearch = []failingDepth{
	{"a higher score found", suiteFENs[3], 7, true},
	{"a piece lost", "1r3r1k/p6p/1q1pNnpb/4p3/2Q1B3/3NP1P1/PP5P/R3K2R w KQ - 5 21", 5, false},
}

var failingDepths = append([]failingDepth{perpetualFound}, failsWithALongSecondSearch...)

func (f *failingDepth) nodesAroundTheSecondSearch(t *testing.T) (Result, uint64, uint64) {
	t.Helper()
	s, p, kept := searchedAndReady(t, f.fen, f.depth-1)
	w := window{rules: &aspirationWindows, centre: kept.Score}
	score := s.root(p, s.rootMoves.Moves(), f.depth, w.alpha(), w.beta())
	if w.holds(score) || score > kept.Score != f.failsHigh {
		t.Fatalf("%s: depth %d scores %d after %d, want it outside the first window, above it: %v",
			f.name, f.depth, score, kept.Score, f.failsHigh)
	}
	return kept, s.nodes, nodesPerDepth(t, f.fen, f.depth)[f.depth-1]
}

func TestANodeLimitInsideASecondSearchKeepsTheLastCompletedDepth(t *testing.T) {
	const samples = 40
	for _, f := range failingDepths {
		want, failed, completed := f.nodesAroundTheSecondSearch(t)
		want.Interrupted = true
		p := positionAfter(t, f.fen, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		for i := range uint64(samples) {
			want.Nodes = failed + 1 + i*(completed-failed-1)/samples
			s.NewGame()
			if got := s.Search(&p, &Limits{Depth: MaxPly, Nodes: want.Nodes}); got != want {
				t.Fatalf("%s: a limit inside the second search gives %+v, want %+v", f.name, got, want)
			}
			widenings := s.Widenings()
			if got := widenings.AtLeast(0, 0); got != uint64(f.depth-firstWindowedDepth) {
				t.Fatalf("%s: %d depths with a window are counted, the interrupted one included", f.name, got)
			}
		}
	}
}

func TestAStopOrTheHardLimitInsideASecondSearchKeepsTheLastCompletedDepth(t *testing.T) {
	for _, f := range failsWithALongSecondSearch {
		want, failed, completed := f.nodesAroundTheSecondSearch(t)
		want.Nodes, want.Interrupted = failed|pollMask+1, true
		if want.Nodes >= completed {
			t.Fatalf("%s: the second search ends at node %d, before the poll at %d", f.name, completed, want.Nodes)
		}
		for _, interrupt := range []struct {
			name  string
			after uint64
			now   func(*Searcher) time.Time
		}{
			{"hard limit", failed, func(*Searcher) time.Time { return clockBase.Add(time.Hour) }},
			{"stop", failed - pollMask, func(s *Searcher) time.Time { s.Stop(); return clockBase }},
		} {
			var s *Searcher
			s = NewSearcher(ignoreInfo, func() time.Time {
				if s.nodes <= interrupt.after {
					return clockBase
				}
				return interrupt.now(s)
			}, testHashMB)
			p := positionAfter(t, f.fen, "")
			if got := s.Search(&p, moveTimeLimits(time.Minute, clockBase)); got != want {
				t.Errorf("%s, %s: the interrupted second search gives %+v, want %+v", f.name, interrupt.name, got, want)
			}
		}
	}
}

func TestADepthThatFailsIsReportedOnceWithItsExactScore(t *testing.T) {
	for _, f := range failingDepths {
		var reports []Info
		s := NewSearcher(func(info Info) { reports = append(reports, info) }, time.Now, testHashMB)
		p := positionAfter(t, f.fen, "")
		got := s.Search(&p, &Limits{Depth: f.depth, Nodes: NoNodeLimit})
		w := s.Widenings()
		if w.AtLeast(0, 0) == w[0][0] {
			t.Fatalf("%s: every depth held its first window: the test needs a fail", f.name)
		}
		for i, info := range reports {
			if info.Depth != i+1 {
				t.Fatalf("%s: report %d is for depth %d", f.name, i+1, info.Depth)
			}
		}
		if last := reports[len(reports)-1]; len(reports) != f.depth || last.Score != got.Score {
			t.Errorf("%s: %d reports, the last scoring %d, want %d ending with the result's %d",
				f.name, len(reports), last.Score, f.depth, got.Score)
		}
	}
}

func TestWideningsCountDepthsByTheStepsOfEachSide(t *testing.T) {
	one := Widenings{{10, 4, 1}, {3, 2, 0}, {5, 0, 1}}
	sum := Widenings{}
	sum.Add(&one)
	sum.Add(&one)
	tests := []struct {
		low, high int
		want      uint64
	}{
		{0, 0, 52},
		{1, 0, 22},
		{0, 1, 16},
		{1, 1, 6},
		{2, 0, 12},
		{0, 2, 4},
		{2, 2, 2},
	}
	for _, tt := range tests {
		if got := sum.AtLeast(tt.low, tt.high); got != tt.want {
			t.Errorf("%d depths widened at least %d steps down and %d up, want %d", got, tt.low, tt.high, tt.want)
		}
	}
}

func TestEachSearchCountsItsOwnWidenings(t *testing.T) {
	f := &perpetualFound
	s, p, _ := searchedAndReady(t, f.fen, f.depth)
	if got, want := s.Widenings(), (Widenings{{1, 1, 1}}); got != want {
		t.Fatalf("depths %d to %d widen %v, want the first held, the next opened high once, the last twice: %v",
			firstWindowedDepth, f.depth, got, want)
	}
	s.Search(p, &Limits{Depth: firstWindowedDepth - 1, Nodes: NoNodeLimit})
	if got := s.Widenings(); got != (Widenings{}) {
		t.Fatalf("a search without windows counts %v", got)
	}
}
