package search

import (
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

func TestAMainSearchNodeKeepsItsCheckAndStaticEvaluationInItsFrame(t *testing.T) {
	const ply = 3
	for _, fen := range []string{middlegameFEN, "4k3/8/8/8/7b/8/3P4/3QK3 w - - 0 1"} {
		p := positionAfter(t, fen, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		s.negamax(&p, 1, ply, -Infinity, Infinity, false)
		if f := s.frames[ply]; f.eval != eval.Evaluate(&p) || f.inCheck != p.InCheck() {
			t.Errorf("%q: the frame holds eval %d and check %v, want %d and %v",
				fen, f.eval, f.inCheck, eval.Evaluate(&p), p.InCheck())
		}
	}
}

func TestTheRootKeepsItsStaticEvaluationInTheFirstFrame(t *testing.T) {
	p := positionAfter(t, middlegameFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.Search(&p, &Limits{Depth: 1, Nodes: NoNodeLimit})
	if got := s.frames[0].eval; got != eval.Evaluate(&p) {
		t.Fatalf("the root's frame holds eval %d, want %d", got, eval.Evaluate(&p))
	}
}

func TestTheNullMoveReadsTheStaticEvaluationFromTheFrame(t *testing.T) {
	const ply = 2
	p := positionAfter(t, middlegameFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	f := s.assess(&p, ply)
	beta := f.eval + 1
	if s.nullAllowed(&p, nullMinDepth, ply, beta) {
		t.Fatal("the null move is tried with the frame's evaluation below beta")
	}
	f.eval = beta
	if !s.nullAllowed(&p, nullMinDepth, ply, beta) {
		t.Fatal("the null move ignores the frame's evaluation at beta and evaluates again")
	}
}
