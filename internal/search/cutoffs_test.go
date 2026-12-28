package search

import (
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

func totalCutoffs(c *Cutoffs) uint64 {
	var total uint64
	for kind := range c {
		for _, n := range c[kind] {
			total += n
		}
	}
	return total
}

func TestCutoffsCountTheCuttingMoveByKindAndPlaceInTheOrder(t *testing.T) {
	p := positionAfter(t, suiteFENs[1], "")
	var list board.MoveList
	p.GenerateLegal(&list)
	quiet, capture := legalMove(t, &p, "a2a3"), legalMove(t, &p, "e5f7")
	var order moveOrder
	order.fill(&p, list.Moves(), capture, quiet, noQuietScorer())
	for i := range order.count {
		order.next(i)
	}
	tests := []struct {
		cut  int
		kind CutoffKind
		slot int
	}{
		{0, HashMoveCutoff, 0},
		{1, HashMoveCutoff, 1},
		{2, NoisyCutoff, 2},
		{order.count - 1, QuietCutoff, CutoffSlots - 1},
	}
	var c Cutoffs
	for _, tt := range tests {
		c.count(&p, &order, tt.cut)
		if c[tt.kind][tt.slot] != 1 || totalCutoffs(&c) != 1 {
			t.Fatalf("a cutoff by move %d (%v) counts %v, want one in kind %d slot %d",
				tt.cut, order.searched(tt.cut), c, tt.kind, tt.slot)
		}
		c = Cutoffs{}
	}
}

func TestABetaCutoffInTheMoveLoopIsCounted(t *testing.T) {
	p := positionAfter(t, suiteFENs[0], "")
	var list board.MoveList
	p.GenerateLegal(&list)
	beta := depthOneScore(t, &p, list.Moves()[0].String())
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.moves(&p, 1, 0, beta-1, beta, false, noMove)
	if got := s.Cutoffs(); got[QuietCutoff][0] != 1 || totalCutoffs(&got) != 1 {
		t.Fatalf("one cutoff by the first quiet move counts %v", got)
	}
}

func TestQuiescenceCutoffsAreNotCounted(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	s.Search(&p, &Limits{Depth: 1, Nodes: NoNodeLimit})
	if got := s.Cutoffs(); totalCutoffs(&got) != 0 {
		t.Fatalf("depth 1, where the root never cuts and every child is a quiescence node, counts %v", got)
	}
}

func TestEachSearchCountsOnlyItsOwnCutoffs(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	s.Search(&p, &Limits{Depth: 3, Nodes: NoNodeLimit})
	first := s.Cutoffs()
	s.NewGame()
	s.Search(&p, &Limits{Depth: 3, Nodes: NoNodeLimit})
	if second := s.Cutoffs(); totalCutoffs(&first) == 0 || second != first {
		t.Fatalf("two searches of one tree count %v and then %v, want the same counts", first, second)
	}
}

func TestAddSumsEveryCount(t *testing.T) {
	var sum, one Cutoffs
	one[NoisyCutoff][3], one[QuietCutoff][CutoffSlots-1] = 2, 5
	sum.Add(&one)
	sum.Add(&one)
	if sum[NoisyCutoff][3] != 4 || sum[QuietCutoff][CutoffSlots-1] != 10 || totalCutoffs(&sum) != 14 {
		t.Fatalf("adding %v twice gives %v", one, sum)
	}
}
