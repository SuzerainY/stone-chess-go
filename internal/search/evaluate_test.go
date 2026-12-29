package search

import (
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval/nnue"
)

func staticEval(p *board.Position) int {
	var a nnue.Accumulator
	n := nnue.Embedded()
	n.Refresh(&a, p)
	return clampNetScore(n.Evaluate(&a, p.Side()))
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
		"8/8/8/4k3/8/8/8/3QK3 b - - 0 1",
	} {
		p, err := board.ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := searcherAt(&p).evaluate(&p), staticEval(&p); got != want {
			t.Errorf("%s: the search scores %d, the net %d", fen, got, want)
		}
	}
}
