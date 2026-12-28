package residuals

import (
	"errors"
	"fmt"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	Resamples    = 10000
	Seed         = 1
	lowPerMille  = 25
	highPerMille = 975
	perMille     = 1000
)

var errEmptyResample = errors.New("a resample has no side showing the pattern")

type Interval struct {
	Low, High float64
}

func (i Interval) String() string {
	return fmt.Sprintf("[%+.5f, %+.5f]", i.Low, i.High)
}

func (i Interval) Contains(x float64) bool {
	return i.Low <= x && x <= i.High
}

func Intervals(blocks []Stats, patterns PatternSet) ([NumPatterns]Interval, error) {
	var means [NumPatterns][]float64
	for p := range patterns.All() {
		means[p] = make([]float64, Resamples)
	}
	source := chess.SplitMix(Seed)
	for i := range Resamples {
		sums := resample(blocks, &source)
		for p := range patterns.All() {
			if sums[p].Count == 0 {
				return [NumPatterns]Interval{}, fmt.Errorf("pattern %v, resample %d: %w", p, i+1, errEmptyResample)
			}
			means[p][i] = sums[p].Mean()
		}
	}
	var intervals [NumPatterns]Interval
	for p := range patterns.All() {
		slices.Sort(means[p])
		intervals[p] = Interval{Low: percentile(means[p], lowPerMille), High: percentile(means[p], highPerMille)}
	}
	return intervals, nil
}

func resample(blocks []Stats, source *chess.SplitMix) [NumPatterns]Tally {
	var sums [NumPatterns]Tally
	for range blocks {
		drawn := &blocks[source.Below(len(blocks))]
		for p := range sums {
			sums[p].merge(drawn.Patterns[p].Showing)
		}
	}
	return sums
}

func percentile(sorted []float64, q int) float64 {
	return sorted[(len(sorted)*q+perMille-1)/perMille-1]
}
