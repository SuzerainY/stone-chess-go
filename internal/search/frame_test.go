package search

import (
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const checkedRootFEN = "4k3/8/8/8/7b/8/3P4/3QK3 w - - 0 1"

func TestAMainSearchNodeKeepsWhetherItIsInCheckInItsFrame(t *testing.T) {
	const ply = 3
	for _, fen := range []string{middlegameFEN, checkedRootFEN} {
		p := positionAfter(t, fen, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		s.negamax(&p, 1, ply, -Infinity, Infinity, false)
		if got := s.frameAt(ply).inCheck; got != p.InCheck() {
			t.Errorf("%q: the frame holds check %v, want %v", fen, got, p.InCheck())
		}
	}
}

func TestAMainSearchNodeKeepsItsStaticEvaluationInItsFrameAndNoneInCheck(t *testing.T) {
	const ply, stale = 3, 12345
	for _, fen := range []string{middlegameFEN, checkedRootFEN} {
		p := positionAfter(t, fen, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		s.frameAt(ply).eval = stale
		s.negamax(&p, 1, ply, -Infinity, Infinity, false)
		want := leafScore(&p)
		if p.InCheck() {
			want = noEval
		}
		if got := s.frameAt(ply).eval; got != want {
			t.Errorf("%q: the frame holds the evaluation %d, want %d", fen, got, want)
		}
	}
}

func TestTheRootKeepsItsStaticEvaluationInTheFirstFrame(t *testing.T) {
	p := positionAfter(t, middlegameFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.Search(&p, &Limits{Depth: 1, Nodes: NoNodeLimit})
	if got, want := s.frameAt(0).eval, leafScore(&p); got != want {
		t.Fatalf("the root's frame holds the evaluation %d, want %d", got, want)
	}
}

func TestNoEvaluationIsBelowEveryBeta(t *testing.T) {
	for trend := range improvements {
		if noEval >= -MateBound || noEval-reverseFutilityMargins[trend][1] >= -Infinity+1 {
			t.Fatalf("noEval %d is not below every beta a pruning rule can see", noEval)
		}
	}
}

func TestTheRootKeepsWhetherItIsInCheckInTheFirstFrame(t *testing.T) {
	p := positionAfter(t, checkedRootFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.Search(&p, &Limits{Depth: 1, Nodes: NoNodeLimit})
	if !s.frameAt(0).inCheck {
		t.Fatal("the root's frame says it is not in check")
	}
}

func TestTheNullMoveNeedsTheStaticEvaluationAtLeastBeta(t *testing.T) {
	const ply = 2
	p := positionAfter(t, middlegameFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.assess(&p, ply)
	beta := leafScore(&p)
	if !s.nullAllowed(&p, nullMinDepth, ply, beta-1, beta) {
		t.Fatal("the null move is not tried with the evaluation at beta")
	}
	if s.nullAllowed(&p, nullMinDepth, ply, beta, beta+1) {
		t.Fatal("the null move is tried with the evaluation below beta")
	}
}

func TestANodeImprovesOnlyWhenItsEvaluationIsAboveTheReferenceTwoPliesUp(t *testing.T) {
	const ply = 4
	p := positionAfter(t, middlegameFEN, "")
	evaluation := eval.Evaluate(&p)
	cases := []struct {
		name      string
		fen       string
		reference int
		want      improvement
	}{
		{"the evaluation is above the reference", middlegameFEN, evaluation - 1, improving},
		{"the evaluation equals the reference", middlegameFEN, evaluation, notImproving},
		{"the evaluation is below the reference", middlegameFEN, evaluation + 1, notImproving},
		{"there is no reference", middlegameFEN, noEval, improving},
		{"the node is in check, with no reference", checkedRootFEN, noEval, notImproving},
		{"the node is in check, below the reference", checkedRootFEN, -Infinity + 1, notImproving},
	}
	for _, c := range cases {
		q := positionAfter(t, c.fen, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		s.frameAt(ply - ancestors).reference = c.reference
		s.assess(&q, ply)
		if got := s.frameAt(ply).improvement; got != c.want {
			t.Errorf("%s: improvement %d, want %d", c.name, got, c.want)
		}
	}
}

func TestANodeHandsItsGrandchildrenItsEvaluationOrInCheckItsGrandparents(t *testing.T) {
	const ply, grandparents = 4, 54321
	for _, fen := range []string{middlegameFEN, checkedRootFEN} {
		p := positionAfter(t, fen, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		s.frameAt(ply - ancestors).unscaled = grandparents
		s.assess(&p, ply)
		want := eval.Evaluate(&p)
		if p.InCheck() {
			want = grandparents
		}
		if got := s.frameAt(ply).reference; got != want {
			t.Errorf("%q: the reference is %d, want %d", fen, got, want)
		}
	}
}

func TestBelowANodeInCheckANodeComparesWithFourPliesUp(t *testing.T) {
	cases := []struct {
		name      string
		fourUp    string
		want      improvement
		reference func(int) int
	}{
		{"four plies up was lower", middlegameFEN, improving, func(e int) int { return e - 1 }},
		{"four plies up was equal", middlegameFEN, notImproving, func(e int) int { return e }},
		{"four plies up was in check too", checkedRootFEN, improving, nil},
	}
	for _, c := range cases {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		node := positionAfter(t, middlegameFEN, "")
		evaluation := eval.Evaluate(&node)
		fourUp, checked := positionAfter(t, c.fourUp, ""), positionAfter(t, checkedRootFEN, "")
		s.assess(&fourUp, 0)
		if c.reference != nil {
			s.frameAt(0).unscaled = c.reference(evaluation)
		}
		s.assess(&checked, 2)
		s.assess(&node, 4)
		if got := s.frameAt(4).improvement; got != c.want {
			t.Errorf("%s: improvement %d, want %d", c.name, got, c.want)
		}
	}
}

func TestTheFirstTwoPliesHaveNoReferenceSoTheyImprove(t *testing.T) {
	p := positionAfter(t, middlegameFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.Search(&p, &Limits{Depth: 4, Nodes: NoNodeLimit})
	for ply := range ancestors {
		s.assess(&p, ply)
		if got := s.frameAt(ply).improvement; got != improving {
			t.Errorf("ply %d: improvement %d, want improving", ply, got)
		}
		if f := s.frameAt(ply - ancestors); f.eval != noEval || f.unscaled != noEval || f.reference != noEval {
			t.Errorf("the frame %d plies before the root holds %d, %d and %d, want no evaluation", ancestors-ply,
				f.eval, f.unscaled, f.reference)
		}
	}
}

func TestTheHalfmoveClockLeavesImprovementAsItIs(t *testing.T) {
	const ply = 2
	fens := []string{"4k3/8/8/8/8/8/4P3/3RK3 w - - 0 80", "4k3/8/8/8/8/8/4P3/3RK3 w - - 80 80"}
	early := positionAfter(t, fens[0], "")
	justBelow := eval.Evaluate(&early) - 1
	for _, reference := range []int{-200, 0, 200, justBelow} {
		var got [2]improvement
		for i, fen := range fens {
			p := positionAfter(t, fen, "")
			s := NewSearcher(ignoreInfo, time.Now, testHashMB)
			s.frameAt(ply - ancestors).reference = reference
			s.assess(&p, ply)
			got[i] = s.frameAt(ply).improvement
		}
		if got[0] != got[1] {
			t.Errorf("reference %d: improvement %d at clock 0 but %d at clock 80", reference, got[0], got[1])
		}
	}
}

func TestPruningReadsTheScaledEvaluationAndImprovementTheUnscaledOne(t *testing.T) {
	const ply = 2
	halving := halvingFiftyMove()
	p := positionAfter(t, halvedFEN, "")
	unscaled := eval.Evaluate(&p)
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.fiftyMove = &halving
	s.frameAt(ply - ancestors).reference = unscaled - 1
	s.assess(&p, ply)
	f := s.frameAt(ply)
	if want := halving.scale(unscaled, p.Halfmove()); f.eval != want {
		t.Errorf("the frame's evaluation is %d, want the halved %d", f.eval, want)
	}
	if f.unscaled != unscaled || f.reference != unscaled {
		t.Errorf("the frame keeps %d and hands on %d, want the unscaled %d", f.unscaled, f.reference, unscaled)
	}
	if f.improvement != improving {
		t.Errorf("improvement %d against the unscaled %d, want improving", f.improvement, unscaled-1)
	}
}
