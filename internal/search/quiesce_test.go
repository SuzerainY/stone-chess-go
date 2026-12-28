package search

import (
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

func quiesceAt(t *testing.T, fen string, ply int) (int, int) {
	t.Helper()
	p := positionAfter(t, fen, "")
	return NewSearcher(ignoreInfo, time.Now, testHashMB).quiesce(&p, ply, -Infinity, Infinity), eval.Evaluate(&p)
}

func TestQuiescenceStandsPatWhenNoCaptureHelps(t *testing.T) {
	if got, standPat := quiesceAt(t, "4k3/8/4p3/3p4/8/8/8/3QK3 w - - 0 1", 1); got != standPat {
		t.Fatalf("quiescence scores %d, want the stand-pat %d: the defended pawn is not worth the queen", got, standPat)
	}
}

func TestQuiescenceSearchesEveryEvasionWithoutStandingPat(t *testing.T) {
	const fen = "r3k3/2N5/8/8/8/8/8/4K3 b - - 0 1"
	got, standPat := quiesceAt(t, fen, 1)
	p := positionAfter(t, fen, "")
	if want := quiescenceOracle(&p, 1); got != want || got >= standPat {
		t.Fatalf("in check quiescence scores %d, want %d below the stand-pat %d: the fork wins the rook",
			got, want, standPat)
	}
}

func TestQuiescenceScoresCheckmate(t *testing.T) {
	if got, _ := quiesceAt(t, "k6R/8/1K6/8/8/8/8/8 b - - 0 1", 3); got != -Mate+3 {
		t.Fatalf("checkmate at ply 3 scores %d, want %d", got, -Mate+3)
	}
}

func TestQuiescenceScoresInsufficientMaterialAsADraw(t *testing.T) {
	if got, standPat := quiesceAt(t, "4k3/8/8/8/8/8/8/2B1K3 b - - 0 1", 1); got != Draw || standPat == Draw {
		t.Fatalf("KBvK scores %d with an evaluation of %d, want a draw", got, standPat)
	}
}

func TestQuiescenceEvaluatesAtThePlyLimit(t *testing.T) {
	if got, standPat := quiesceAt(t, "4k3/8/8/3q4/8/8/8/3RK3 w - - 0 1", MaxPly); got != standPat {
		t.Fatalf("at the ply limit quiescence scores %d, want the evaluation %d", got, standPat)
	}
}

func quiesceNodes(t *testing.T, fen string) (int, uint64) {
	t.Helper()
	p := positionAfter(t, fen, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	return s.quiesce(&p, 1, -Infinity, Infinity), s.nodes
}

func TestQuiescenceSkipsCapturesThatLoseTheExchange(t *testing.T) {
	const fen = "4k3/3n4/8/1Q2p3/8/8/8/4RK2 w - - 0 1"
	got, nodes := quiesceNodes(t, fen)
	p := positionAfter(t, fen, "")
	if want := quiescenceOracle(&p, 1); got != eval.Evaluate(&p) || got != want || nodes != 1 {
		t.Fatalf("quiescence scores %d after %d nodes, want the stand-pat %d after 1: every capture loses "+
			"material to a recapture SEE counts, though the knight is pinned", got, nodes, want)
	}
}

func TestQuiescenceSearchesEvasionsThatLoseTheExchange(t *testing.T) {
	const fen = "k3r3/8/8/8/8/8/3Q2PP/4r2K w - - 0 1"
	got, nodes := quiesceNodes(t, fen)
	p := positionAfter(t, fen, "")
	if want := quiescenceOracle(&p, 1); got != want || nodes == 1 {
		t.Fatalf("in check quiescence scores %d after %d nodes, want %d from Qxe1, the only evasion", got, nodes, want)
	}
}

func TestQuiescenceSearchesPromotionsThatLoseTheExchange(t *testing.T) {
	const fen = "7r/P7/8/8/8/8/8/K1k5 w - - 0 1"
	if _, nodes := quiesceNodes(t, fen); nodes == 1 {
		t.Fatal("quiescence skipped a8=Q: promotions are searched whatever their exchange")
	}
}
