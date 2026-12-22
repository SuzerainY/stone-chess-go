package search

import (
	"testing"
	"time"
)

func TestReverseFutilityMarginsAreAHundredPerPlyAPlyLessWhenImprovingUpToDepthSixAndNeverPruneBeyond(t *testing.T) {
	for trend, margins := range reverseFutilityMargins {
		for depth, margin := range margins {
			want := neverPrunes
			if depth >= 1 && depth <= 6 {
				want = 100 * max(depth-trend, 1)
			}
			if margin != want {
				t.Errorf("improvement %d: the margin at depth %d is %d, want %d", trend, depth, margin, want)
			}
		}
	}
	if Infinity-neverPrunes >= 1-Infinity {
		t.Fatalf("an evaluation of %d less the never-prune margin %d reaches the lowest beta", Infinity, neverPrunes)
	}
}

func TestTheFrontierMarginIsAHundredWhetherOrNotTheNodeIsImproving(t *testing.T) {
	for trend := range improvements {
		if got := reverseFutilityMargins[trend][1]; got != 100 {
			t.Errorf("improvement %d: the margin at depth 1 is %d, want 100", trend, got)
		}
	}
}

type reverseFutilityCase struct {
	name, fen string
	depth     int
	shift     int
	beta      int
	afterNull bool
	pvWindow  bool
	want      bool
}

func TestReverseFutilityPrunesOnlyWhenEveryConditionHolds(t *testing.T) {
	const deep, tooDeep = reverseFutilityMaxDepth, reverseFutilityMaxDepth + 1
	cases := []reverseFutilityCase{
		{name: "the evaluation less the margin is exactly beta", fen: queenUpFEN, depth: 1, want: true},
		{name: "the evaluation less the margin is one below beta", fen: queenUpFEN, depth: 1, shift: 1},
		{name: "at the deepest depth", fen: queenUpFEN, depth: deep, want: true},
		{name: "one ply deeper, with the margin a ply further on the line", fen: queenUpFEN, depth: tooDeep},
		{name: "a PV node, whose window is wider than one", fen: queenUpFEN, depth: 1, pvWindow: true},
		{name: "in check, where the frame holds no evaluation", fen: checkedRootFEN, depth: 1, beta: 1 - MateBound},
		{name: "beta is a mated score", fen: queenUpFEN, depth: 1, beta: -MateBound},
		{name: "beta is just above a mated score", fen: queenUpFEN, depth: 1, beta: 1 - MateBound, want: true},
		{name: "beta is a mate score, which no evaluation reaches", fen: queenUpFEN, depth: 1, beta: MateBound},
		{name: "the halfmove clock is past the table's trust", fen: lateClockFEN, depth: 1},
		{name: "the halfmove clock is within the table's trust", fen: earlierClockFEN, depth: 1, want: true},
		{name: "just after a null move", fen: queenUpFEN, depth: 1, afterNull: true, want: true},
		{name: "only king and pawns to move", fen: "4k3/8/8/8/8/8/PPPP4/4K3 w - - 0 1", depth: 1},
		{name: "pieces against king and pawns", fen: "4k3/pppp4/8/8/8/8/8/3QK3 w - - 0 1", depth: 1, want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			const ply = 2
			p := positionAfter(t, c.fen, "")
			s := NewSearcher(ignoreInfo, time.Now, testHashMB)
			s.assess(&p, ply)
			s.frameAt(ply).afterNull = c.afterNull
			beta := c.beta
			if beta == 0 {
				beta = s.frameAt(ply).eval - marginAt(s, ply, min(c.depth, deep)) -
					reverseFutilityMarginPerPly*max(c.depth-deep, 0) + c.shift
			}
			alpha := beta - 1
			if c.pvWindow {
				alpha = beta - 2
			}
			if got := s.reverseFutilityPrunes(&p, c.depth, ply, alpha, beta); got != c.want {
				t.Fatalf("at depth %d, window (%d, %d), evaluation %d: prunes %v, want %v",
					c.depth, alpha, beta, s.frameAt(ply).eval, got, c.want)
			}
		})
	}
}

func TestReverseFutilityReturnsBetaWithoutSearchingAMoveOrStoringAnEntry(t *testing.T) {
	const ply = 2
	for depth := 1; depth <= reverseFutilityMaxDepth; depth++ {
		p := positionAfter(t, queenUpFEN, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		s.assess(&p, ply)
		beta := s.frameAt(ply).eval - marginAt(s, ply, depth)
		got := s.negamax(&p, depth, ply, beta-1, beta, false)
		if got != beta || s.nodes != 1 || s.Prunings().ReverseFutility[depth] != 1 {
			t.Fatalf("depth %d, beta %d: scores %d in %d nodes, counting %d prunings; want beta in 1 node, counted",
				depth, beta, got, s.nodes, s.Prunings().ReverseFutility[depth])
		}
		if hit := s.tt.probe(p.Key()); hit != 0 {
			t.Fatalf("depth %d: the pruned node stored %#x", depth, uint64(hit))
		}
	}
}

func TestANodeJustOutsideTheMarginSearchesItsMoves(t *testing.T) {
	const ply, depth = 2, 2
	p := positionAfter(t, queenUpFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.assess(&p, ply)
	beta := s.frameAt(ply).eval - marginAt(s, ply, depth) + 1
	s.negamax(&p, depth, ply, beta-1, beta, false)
	if s.nodes == 1 || s.Prunings().ReverseFutility[depth] != 0 {
		t.Fatalf("beta %d one above the margin: %d nodes and %d prunings, want moves searched and no pruning",
			beta, s.nodes, s.Prunings().ReverseFutility[depth])
	}
}

func TestATableCutoffComesBeforeReverseFutility(t *testing.T) {
	const ply, depth = 2, 1
	p := positionAfter(t, queenUpFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.tt.advance()
	s.assess(&p, ply)
	beta := s.frameAt(ply).eval - marginAt(s, ply, depth)
	stored := beta + 7
	s.tt.store(p.Key(), newRecord(noMove, toTable(stored, ply), depth, exactBound))
	if got := s.negamax(&p, depth, ply, beta-1, beta, false); got != stored {
		t.Fatalf("an exact entry of %d at a prunable node gives %d, want the entry's score", stored, got)
	}
}

func TestADrawnNodeIsScoredBeforeReverseFutility(t *testing.T) {
	const ply, depth = 6, 1
	p := positionAfter(t, queenUpFEN, "d1c1 e8d8 c1d1 d8e8")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.assess(&p, ply)
	beta := s.frameAt(ply).eval - marginAt(s, ply, depth)
	if got := s.negamax(&p, depth, ply, beta-1, beta, false); got != Draw {
		t.Fatalf("a queen up, repeated within the search, scores %d with beta %d, want a draw", got, beta)
	}
}

func marginAt(s *Searcher, ply, depth int) int {
	return s.futility[s.frameAt(ply).improvement][depth]
}

func withoutReverseFutility(s *Searcher) {
	never := neverPruningMargins()
	s.futility = &never
}

func sumByDepth(counts *[MaxPly + 1]uint64) uint64 {
	var sum uint64
	for _, n := range counts {
		sum += n
	}
	return sum
}

func TestANeverPruningMarginTablePrunesNothing(t *testing.T) {
	const depth = 6
	for _, off := range []bool{false, true} {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		if off {
			withoutReverseFutility(s)
		}
		p := positionAfter(t, suiteFENs[1], "")
		s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
		prunings := s.Prunings()
		if pruned := sumByDepth(&prunings.ReverseFutility); (pruned == 0) != off {
			t.Fatalf("with the never-prune table %v, %d nodes were pruned", off, pruned)
		}
	}
}

func TestASearchClearsThePruningsCount(t *testing.T) {
	p := positionAfter(t, suiteFENs[1], "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.Search(&p, &Limits{Depth: 6, Nodes: NoNodeLimit})
	first := s.Prunings()
	s.NewGame()
	s.Search(&p, &Limits{Depth: 6, Nodes: NoNodeLimit})
	if second := s.Prunings(); second != first {
		t.Fatalf("the same search counted %v after %v", second, first)
	}
}

func TestAddSumsPrunings(t *testing.T) {
	var sum, one Prunings
	one.ReverseFutility[1], one.ReverseFutility[6], one.LateMoves[1], one.LateMoves[4] = 3, 2, 7, 5
	one.LosingCaptures[2] = 8
	sum.Add(&one)
	sum.Add(&one)
	var want Prunings
	want.ReverseFutility[1], want.ReverseFutility[6], want.LateMoves[1], want.LateMoves[4] = 6, 4, 14, 10
	want.LosingCaptures[2] = 16
	if sum != want {
		t.Fatalf("twice %v sums to %v", one, sum)
	}
}
