package pawnresiduals

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const (
	testK     = 0.00692053
	tolerance = 1e-12
)

func TestTallyMeanWeighsEachResidual(t *testing.T) {
	var tally Tally
	tally.add(1, 3)
	tally.add(-1, 1)
	if got := tally.Mean(); got != 0.5 || tally.Count != 2 {
		t.Fatalf("mean %v over %d, want 0.5 over 2", got, tally.Count)
	}
}

func TestAddPositionScoresThePatternsSideFromItsView(t *testing.T) {
	const fen = "3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25"
	p := mustParse(t, fen)
	var s Stats
	s.AddPosition(&p, 1, testK)
	blackScore := -eval.Evaluate(&p)
	expected := Expected(blackScore, testK)
	got := s.Showing[Backward]
	if got.Count != 1 || math.Abs(got.Weight-expected*(1-expected)) > tolerance ||
		math.Abs(got.Mean()-(0-expected)) > tolerance {
		t.Fatalf("backward tally %+v, want Black's loss against %v weighted by P(1-P)", got, expected)
	}
	if s.Showing[Doubled].Count != 0 || s.Lines != 1 {
		t.Fatalf("doubled %+v over %d lines, want no side over 1 line", s.Showing[Doubled], s.Lines)
	}
}

func TestExpectedIsOneHalfAtZeroAndSymmetric(t *testing.T) {
	if Expected(0, testK) != 0.5 {
		t.Fatal("an even score does not expect a half")
	}
	if got := Expected(100, testK) + Expected(-100, testK); math.Abs(got-1) > tolerance {
		t.Fatalf("Expected(100) + Expected(-100) = %v, want 1", got)
	}
}
