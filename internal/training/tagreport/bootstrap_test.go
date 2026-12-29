package tagreport

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
)

func TestPercentilesCutTwoAndAHalfPercentFromEachTail(t *testing.T) {
	xs := make([]float64, Resamples)
	for i := range xs {
		xs[i] = float64(Resamples - 1 - i)
	}
	if got := percentiles(xs); got != (interval{25, 974}) {
		t.Errorf("percentiles of 0..999 = %+v, want {25 974}", got)
	}
}

func TestPercentilesLeaveOutResamplesWithNoEstimate(t *testing.T) {
	xs := []float64{math.NaN(), 3, math.NaN(), 1, 2}
	if got := percentiles(xs); got != (interval{1, 3}) {
		t.Errorf("percentiles = %+v, want {1 3}", got)
	}
	got := percentiles([]float64{math.NaN()})
	if !math.IsNaN(got.low) || !math.IsNaN(got.high) {
		t.Errorf("percentiles of no estimate = %+v, want NaN", got)
	}
}

func TestAShareTheSameInEveryBucketHasAnIntervalOfNoWidth(t *testing.T) {
	var tally Tally
	for b := range Buckets {
		tally.Add(b, rookEnding)
		tally.Add(b, untaggedEnding)
	}
	intervals := bootstrap(int(positiontags.NumTags), tally.shares)
	if got := intervals[positiontags.RookEnding]; got != (interval{0.5, 0.5}) {
		t.Errorf("rook-ending interval %+v, want {0.5 0.5}", got)
	}
}

func TestAShareThatVariesByBucketHasAnIntervalAroundIt(t *testing.T) {
	var tally Tally
	for b := range Buckets {
		tally.Add(b, untaggedEnding)
		if b%2 == 0 {
			tally.Add(b, rookEnding)
		}
	}
	estimates := make([]float64, positiontags.NumTags)
	tally.shares(UnitWeights(), estimates)
	got := bootstrap(int(positiontags.NumTags), tally.shares)[positiontags.RookEnding]
	share := estimates[positiontags.RookEnding]
	if !(got.low < share && share < got.high) || got.high-got.low > 0.1 {
		t.Errorf("share %v with interval %+v, want a narrow interval around it", share, got)
	}
}

func TestATagsDifferenceFromTheMeanIsPairedWithinEachResample(t *testing.T) {
	var tally Tally
	for b := range Buckets {
		shift := float64(b % 7)
		tally.AddValue(b, rookEnding, shift+1)
		tally.AddValue(b, untaggedEnding, shift-1)
	}
	size := int(positiontags.NumTags) + 1
	got := bootstrap(size, tally.values.differences)[positiontags.RookEnding]
	if math.Abs(got.low-1) > 1e-9 || math.Abs(got.high-1) > 1e-9 {
		t.Errorf("rook-ending's difference %+v, want exactly 1 in every resample", got)
	}
	means := bootstrap(size, tally.values.means)[positiontags.RookEnding]
	if means.high-means.low < 0.1 {
		t.Errorf("rook-ending's mean %+v should vary with the buckets drawn", means)
	}
}
