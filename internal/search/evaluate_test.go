package search

import (
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval/nnue"
)

func netEval(p *board.Position) int {
	var a nnue.Accumulator
	n := nnue.Embedded()
	n.Refresh(&a, p)
	return clampNetScore(n.Evaluate(&a, p.Side()))
}

func staticEval(p *board.Position) int {
	score, known := eval.KnownWin(p)
	switch {
	case !known:
		return netEval(p)
	case len(legalMoves(p)) == 0:
		return noMoveScore(p, 0)
	default:
		return clampNetScore(score)
	}
}

func searcherAt(p *board.Position) *Searcher {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.stack.Reset(p)
	return s
}

func TestTheNetsScoreIsClampedWellBelowMateScores(t *testing.T) {
	for _, c := range []struct{ score, want int }{
		{0, 0},
		{netScoreLimit, netScoreLimit},
		{netScoreLimit + 1, netScoreLimit},
		{-netScoreLimit - 1, -netScoreLimit},
		{MateBound, netScoreLimit},
		{-Infinity, -netScoreLimit},
	} {
		if got := clampNetScore(c.score); got != c.want {
			t.Errorf("clamp of %d is %d, want %d", c.score, got, c.want)
		}
	}
	if netScoreLimit >= MateBound/2 {
		t.Fatalf("the clamp %d leaves no room below MateBound %d for tablebase scores", netScoreLimit, MateBound)
	}
}

func TestTheSearchScoresANodeWithTheEmbeddedNet(t *testing.T) {
	for _, fen := range []string{
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"8/8/8/4k3/8/8/8/3BK3 b - - 0 1",
		"4k3/8/8/8/8/8/8/1N2K3 w - - 0 1",
		"8/8/8/3k4/8/8/8/1N2K1N1 w - - 0 1",
		"8/8/8/3k4/8/4B3/8/2B1K3 w - - 0 1",
		"k7/8/8/8/8/8/P7/2B1K3 w - - 0 1",
		"4k3/8/8/8/8/8/P7/1N2K3 w - - 0 1",
		"4k3/7p/8/8/8/8/8/R3K3 w - - 0 1",
	} {
		p := positionAfter(t, fen, "")
		if got, want := searcherAt(&p).evaluate(&p, 0), netEval(&p); got != want {
			t.Errorf("%s: the search scores %d, the net %d", fen, got, want)
		}
	}
}

func TestABareKingAgainstMatingMaterialIsScoredByTheKnownWin(t *testing.T) {
	for _, fen := range []string{
		"8/8/8/3k4/8/8/7Q/4K3 w - - 0 1",
		"8/8/8/3k4/8/8/7Q/4K3 b - - 0 1",
		"4k3/8/8/8/8/8/PP6/R3K3 w - - 0 1",
		"7k/8/8/8/8/8/8/2B1KN2 w - - 0 1",
		"7k/8/8/8/8/8/PPPP4/QQQQK3 w - - 0 1",
	} {
		p := positionAfter(t, fen, "")
		known, _ := eval.KnownWin(&p)
		if got := searcherAt(&p).evaluate(&p, 0); got != known || got == netEval(&p) {
			t.Errorf("%s: the search scores %d, want the known win %d, not the net's %d", fen, got, known, netEval(&p))
		}
	}
}

func TestKnownWinsFitBelowTheClampWithRoomForTheMopUp(t *testing.T) {
	if eval.MaxKnownWin >= netScoreLimit {
		t.Fatalf("a known win can reach %d, at or above the clamp %d", eval.MaxKnownWin, netScoreLimit)
	}
	corner, centre := positionAfter(t, "7k/8/8/8/8/8/PPPP4/QQQQK3 w - - 0 1", ""),
		positionAfter(t, "8/8/8/4k3/8/8/PPPP4/QQQQK3 w - - 0 1", "")
	if searcherAt(&corner).evaluate(&corner, 0) <= searcherAt(&centre).evaluate(&centre, 0) {
		t.Fatal("beside four queens, the cornered bare king does not score above the centred one")
	}
}

func TestABareKingWithNoLegalMoveIsStalematedOrMated(t *testing.T) {
	stalemated := positionAfter(t, "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", "")
	mated := positionAfter(t, "7k/6Q1/6K1/8/8/8/8/8 b - - 0 1", "")
	for _, ply := range []int{3, MaxPly} {
		if got := searcherAt(&stalemated).evaluate(&stalemated, ply); got != Draw {
			t.Errorf("stalemate at ply %d scores %d, want %d", ply, got, Draw)
		}
		if got := searcherAt(&mated).evaluate(&mated, ply); got != -Mate+ply {
			t.Errorf("checkmate at ply %d scores %d, want %d", ply, got, -Mate+ply)
		}
	}
}
