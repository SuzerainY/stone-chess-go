package residuals

import (
	"math"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	testK     = 0.00692053
	tolerance = 1e-12
)

func TestTallyMeanWeighsEachResidual(t *testing.T) {
	var tally Tally
	tally.add(sideResidual{residual: 1, weight: 3})
	tally.add(sideResidual{residual: -1, weight: 1})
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
	got := s.Patterns[Backward].Showing
	if got.Count != 1 || math.Abs(got.Weight-expected*(1-expected)) > tolerance ||
		math.Abs(got.Mean()-(0-expected)) > tolerance {
		t.Fatalf("backward tally %+v, want Black's loss against %v weighted by P(1-P)", got, expected)
	}
	without := s.Patterns[Backward].Without
	if without.Count != 1 || math.Abs(without.Mean()-expected) > tolerance {
		t.Fatalf("backward without %+v, want White's win against %v", without, 1-expected)
	}
	if d := s.Patterns[Doubled]; d.Showing.Count != 0 || d.Without.Count != 2 || d.Positions != 1 || s.Lines != 1 {
		t.Fatalf("doubled %+v over %d lines, want both sides without it over 1 line", d, s.Lines)
	}
}

func statsOf(t *testing.T, lines ...string) Stats {
	t.Helper()
	blocks, err := ReadBlocks(strings.NewReader(strings.Join(lines, "")), testK)
	if err != nil {
		t.Fatal(err)
	}
	return Total(blocks)
}

func TestTheSidesWithoutAPatternSumToMinusTheSidesShowingIt(t *testing.T) {
	s := statsOf(t, isolatedLine, backwardLine, doubledLine, rooksLine, rookedTooLateLine)
	for p := range NumPatterns {
		ps := s.Patterns[p]
		if math.Abs(ps.Without.WeightedSum+ps.Showing.WeightedSum) > tolerance {
			t.Errorf("%v: without %v, showing %v", p, ps.Without.WeightedSum, ps.Showing.WeightedSum)
		}
		if ps.Showing.Count+ps.Without.Count != 2*ps.Positions {
			t.Errorf("%v: %d sides showing and %d without in %d positions", p, ps.Showing.Count, ps.Without.Count,
				ps.Positions)
		}
	}
}

func TestRookPatternsCountOnlyTheirPopulation(t *testing.T) {
	s := statsOf(t, isolatedLine, backwardLine, doubledLine, rooksLine, rookedTooLateLine)
	for _, p := range []Pattern{RookOpen, RookHalfOpen} {
		if got := s.Patterns[p].Positions; got != 2 {
			t.Errorf("%v: %d positions, want the 2 with a rook on each side from phase 6", p, got)
		}
	}
	if got := s.Patterns[Isolated].Positions; got != s.Lines {
		t.Errorf("isolated: %d positions, want all %d", got, s.Lines)
	}
}

func TestOverlapsCountTheSidesShowingBothPatterns(t *testing.T) {
	s := statsOf(t, rooksLine, backwardLine)
	if got := s.Both[RookOpen][RookHalfOpen]; got != 1 {
		t.Errorf("rook-open and rook-half-open: %d sides, want 1", got)
	}
	if got := s.Both[Backward][RookHalfOpen]; got != 0 {
		t.Errorf("backward and rook-half-open: %d sides, want 0, since they show opposite sides", got)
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
