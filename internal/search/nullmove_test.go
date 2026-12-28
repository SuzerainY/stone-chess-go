package search

import (
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	middlegameFEN   = "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10"
	queenUpFEN      = "4k3/pppppppp/8/8/8/8/PPPPPPPP/3QK3 w - - 0 1"
	lateClockFEN    = "4k3/8/8/8/8/8/4P3/3RK3 w - - 90 80"
	earlierClockFEN = "4k3/8/8/8/8/8/4P3/3RK3 w - - 89 80"
)

func TestNullDepthReducesByThreePlusAThirdOfTheDepth(t *testing.T) {
	cases := []struct{ depth, want int }{
		{3, 0}, {5, 0}, {6, 0}, {7, 1}, {9, 2}, {12, 4}, {30, 16},
	}
	for _, c := range cases {
		if got := nullDepth(c.depth); got != c.want {
			t.Errorf("nullDepth(%d) = %d, want %d", c.depth, got, c.want)
		}
	}
}

func TestNullMoveIsTriedOnlyWhenEveryConditionHolds(t *testing.T) {
	const ply = 2
	cases := []struct {
		name, fen        string
		depth, betaShift int
		beta             int
		afterNull        bool
		pvWindow         bool
		want             bool
	}{
		{"every condition holds", middlegameFEN, nullMinDepth, 0, 0, false, false, true},
		{"too shallow", middlegameFEN, nullMinDepth - 1, 0, 0, false, false, false},
		{"just after a null move", middlegameFEN, nullMinDepth, 0, 0, true, false, false},
		{"the halfmove clock is past the table's trust", lateClockFEN, nullMinDepth, 0, 0, false, false, false},
		{"the halfmove clock is within the table's trust", earlierClockFEN, nullMinDepth, 0, 0, false, false, true},
		{"the evaluation is below beta", middlegameFEN, nullMinDepth, 1, 0, false, false, false},
		{"beta is a mate score", middlegameFEN, nullMinDepth, 0, MateBound, false, false, false},
		{"beta is a mated score", middlegameFEN, nullMinDepth, 0, -MateBound, false, false, false},
		{"only king and pawns to move", "4k3/8/8/3n4/8/8/4P3/4K3 w - - 0 1", nullMinDepth, 0, 0, false, false, false},
		{"pieces against king and pawns", "4k3/4p3/8/8/3N4/8/8/4K3 w - - 0 1", nullMinDepth, 0, 0, false, false, true},
		{"in check", "4k3/8/8/8/7b/8/3P4/3QK3 w - - 0 1", nullMinDepth, 0, 0, false, false, false},
		{"a PV node, whose window is wider than one", middlegameFEN, nullMinDepth, 0, 0, false, true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := positionAfter(t, c.fen, "")
			beta := c.beta
			if beta == 0 {
				beta = eval.Evaluate(&p) + c.betaShift
			}
			s := NewSearcher(ignoreInfo, time.Now, testHashMB)
			s.assess(&p, ply)
			s.frameAt(ply).afterNull = c.afterNull
			alpha := beta - 1
			if c.pvWindow {
				alpha = beta - 2
			}
			if got := s.nullAllowed(&p, c.depth, ply, alpha, beta); got != c.want {
				t.Fatalf("nullAllowed at depth %d, window (%d, %d) = %v, want %v", c.depth, alpha, beta, got, c.want)
			}
		})
	}
}

func TestNullMoveCutsWhenPassingStillReachesBeta(t *testing.T) {
	p := positionAfter(t, queenUpFEN, "")
	before := p
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	beta := eval.Evaluate(&p) / 2
	s.assess(&p, 1)
	score, cut := s.nullMove(&p, nullMinDepth, 1, beta-1, beta)
	if !cut || score < beta {
		t.Fatalf("a queen up with beta %d, the null move gives %d, %v; want a cutoff at or above beta",
			beta, score, cut)
	}
	if p != before || s.frameAt(2).afterNull {
		t.Fatal("the null move left the position or its flags changed")
	}
}

func TestNullMoveFailsHighAtBetaRatherThanOnAMateFoundAfterPassing(t *testing.T) {
	if got := unprovenMate(MateBound, 100); got != 100 {
		t.Errorf("a mate score after passing gives %d, want beta 100", got)
	}
	if got := unprovenMate(250, 100); got != 250 {
		t.Errorf("a score of 250 after passing gives %d, want 250", got)
	}
}

var zugzwangMates = []struct {
	name, fen, best string
	depth, mateIn   int
}{
	{"Kf2 leaves Black only king and pawn moves", "8/1P6/p7/8/8/8/4K3/7k w - - 0 1", "e2f2", 5, 3},
	{"Kf6 leaves Black only king and pawn moves", "7k/4Pp2/8/5K2/8/8/3P4/8 w - - 0 1", "f5f6", 7, 4},
}

func TestKingAndPawnZugzwangsAreFoundWithNullMovesOn(t *testing.T) {
	for _, c := range zugzwangMates {
		r := searchTo(t, c.fen, "", c.depth)
		if moves, mate := MateIn(r.Score); r.Best.String() != c.best || !mate || moves != c.mateIn {
			t.Errorf("%s: depth %d on %q plays %v scoring %d, want %s, mate in %d",
				c.name, c.depth, c.fen, r.Best, r.Score, c.best, c.mateIn)
		}
	}
}

func TestTheNullMovesChildKeepsItsStaticEvaluationForItsGrandchildren(t *testing.T) {
	const ply, depth, stale = 1, 7, 12345
	p := positionAfter(t, queenUpFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	passed := p
	passed.MakeNull()
	s.assess(&p, ply)
	s.frameAt(ply + 1).eval = stale
	beta := s.frameAt(ply).eval / 2
	if !s.nullAllowed(&p, depth, ply, beta-1, beta) || nullDepth(depth) == 0 {
		t.Fatalf("the null move at depth %d would not search a main-search child", depth)
	}
	s.nullMove(&p, depth, ply, beta-1, beta)
	if got, want := s.frameAt(ply+1).eval, eval.Evaluate(&passed); got != want {
		t.Fatalf("after passing, the child's frame holds %d, want its evaluation %d", got, want)
	}
}
