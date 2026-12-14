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
		if got := s.frames[ply].inCheck; got != p.InCheck() {
			t.Errorf("%q: the frame holds check %v, want %v", fen, got, p.InCheck())
		}
	}
}

func TestTheRootKeepsWhetherItIsInCheckInTheFirstFrame(t *testing.T) {
	p := positionAfter(t, checkedRootFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.Search(&p, &Limits{Depth: 1, Nodes: NoNodeLimit})
	if !s.frames[0].inCheck {
		t.Fatal("the root's frame says it is not in check")
	}
}

func TestTheNullMoveNeedsTheStaticEvaluationAtLeastBeta(t *testing.T) {
	const ply = 2
	p := positionAfter(t, middlegameFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.assess(&p, ply)
	beta := eval.Evaluate(&p)
	if !s.nullAllowed(&p, nullMinDepth, ply, beta-1, beta) {
		t.Fatal("the null move is not tried with the evaluation at beta")
	}
	if s.nullAllowed(&p, nullMinDepth, ply, beta, beta+1) {
		t.Fatal("the null move is tried with the evaluation below beta")
	}
}
