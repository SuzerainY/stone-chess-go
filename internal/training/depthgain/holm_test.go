package depthgain

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

const (
	testMargin = 0.01
	testError  = 0.001
)

func TestEachTypeTakesTheOutcomeItsSmallestPValueNames(t *testing.T) {
	cases := []struct {
		beyond float64
		want   Outcome
	}{
		{0.05, GainsMore},
		{-0.05, GainsLess},
		{0, LikeContext},
		{testMargin, NotSettled},
		{math.NaN(), NotSettled},
	}
	for _, c := range cases {
		x := []Test{newTest(positiontypes.Outpost, c.beyond, testError, testMargin)}
		holm(x)
		if x[0].Outcome != c.want {
			t.Errorf("beyond %v: %v with p %v, want %v", c.beyond, x[0].Outcome, x[0].P, c.want)
		}
	}
}

func atP(p float64) float64 {
	return testMargin + quantile(p)*testError
}

func TestHolmStopsAtTheFirstTypeAboveItsTail(t *testing.T) {
	tests := []Test{
		newTest(positiontypes.OpenCenter, atP(0.012), testError, testMargin),
		newTest(positiontypes.Outpost, atP(1e-9), testError, testMargin),
		newTest(positiontypes.SafeChecks, 0, testError, testMargin),
		newTest(positiontypes.ThinShield, atP(0.01), testError, testMargin),
		newTest(positiontypes.FewMoves, testMargin, testError, testMargin),
	}
	holm(tests)
	want := []struct {
		tag     positiontypes.Tag
		tail    float64
		outcome Outcome
	}{
		{positiontypes.SafeChecks, familyTail / 5, LikeContext},
		{positiontypes.Outpost, familyTail / 4, GainsMore},
		{positiontypes.ThinShield, familyTail / 3, NotSettled},
		{positiontypes.OpenCenter, familyTail / 2, NotSettled},
		{positiontypes.FewMoves, familyTail, NotSettled},
	}
	for i, w := range want {
		x := tests[i]
		if x.Tag != w.tag || !near(x.Tail, w.tail) || x.Outcome != w.outcome {
			t.Errorf("place %d: %v at tail %v, %v; want %v at %v, %v", i, x.Tag, x.Tail, x.Outcome, w.tag, w.tail,
				w.outcome)
		}
	}
}

func TestASettledTypesIntervalAtItsTailAgreesWithItsOutcome(t *testing.T) {
	tests := []Test{
		newTest(positiontypes.Outpost, 0.02, testError, testMargin),
		newTest(positiontypes.ThinShield, -0.02, testError, testMargin),
		newTest(positiontypes.OpenCenter, 0.001, testError, testMargin),
	}
	holm(tests)
	agrees := [NumOutcomes]func(x Test) bool{
		GainsMore:   func(x Test) bool { return x.Low > testMargin },
		GainsLess:   func(x Test) bool { return x.High < -testMargin },
		LikeContext: func(x Test) bool { return x.Low > -testMargin && x.High < testMargin },
		NotSettled:  func(Test) bool { return false },
		NotJudged:   func(Test) bool { return false },
	}
	for _, x := range tests {
		if !agrees[x.Outcome](x) {
			t.Errorf("%v: %v, but its interval at tail %v is [%v, %v]", x.Tag, x.Outcome, x.Tail, x.Low, x.High)
		}
	}
}

func TestTheStandardErrorIsZeroWhenEveryResampleGivesTheSameGain(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Confirming, 2000, endgameCell.with(positiontypes.Outpost), 3)
	addPositions(tally, g, Confirming, 2000, endgameCell.with(), 1)
	addPositions(tally, g, Confirming, 2000, middlegameCell.with(positiontypes.ThinShield), 2)
	addPositions(tally, g, Confirming, 1000, middlegameCell.with(positiontypes.ThinShield), 1)
	addPositions(tally, g, Confirming, 1000, middlegameCell.with(), 2)
	errs := standardErrors(&tally.halves[Confirming],
		[]positiontypes.Tag{positiontypes.Outpost, positiontypes.ThinShield})
	if errs[0] > tolerance || errs[1] <= tolerance {
		t.Fatalf("standard errors %v, want 0 for a type whose gain never varies and more for one whose does", errs)
	}
}
