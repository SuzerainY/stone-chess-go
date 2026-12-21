package pawnresiduals

import (
	"errors"
	"testing"
)

func TestPercentileIsTheNearestRank(t *testing.T) {
	cases := []struct {
		n, q, want int
	}{
		{Resamples, lowPerMille, 249},
		{Resamples, highPerMille, 9749},
		{10, lowPerMille, 0},
		{10, highPerMille, 9},
		{40, highPerMille, 38},
	}
	for _, c := range cases {
		sorted := make([]float64, c.n)
		for i := range sorted {
			sorted[i] = float64(i)
		}
		if got := percentile(sorted, c.q); got != float64(c.want) {
			t.Errorf("n %d, %d per mille: %v, want %d", c.n, c.q, got, c.want)
		}
	}
}

func blocksOf(residuals ...float64) []Stats {
	blocks := make([]Stats, len(residuals))
	for i, r := range residuals {
		for p := range NumPatterns {
			blocks[i].Showing[p].add(r, 1)
		}
	}
	return blocks
}

func TestIntervalsOfIdenticalBlocksCollapseToTheirMean(t *testing.T) {
	intervals, err := Intervals(blocksOf(-0.25, -0.25, -0.25))
	if err != nil {
		t.Fatal(err)
	}
	for p, i := range intervals {
		if i.Low != -0.25 || i.High != -0.25 {
			t.Errorf("%v: %v, want [-0.25, -0.25]", Pattern(p), i)
		}
	}
}

func TestIntervalsSpanTheBlocksMeans(t *testing.T) {
	intervals, err := Intervals(blocksOf(-1, 1, -1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if i := intervals[Isolated]; i.Low < -1 || i.High > 1 || !i.Contains(0) {
		t.Fatalf("interval %v, want within [-1, 1] and holding 0", i)
	}
}

func TestIntervalsRefuseAResampleWithoutAPatternsSide(t *testing.T) {
	blocks := blocksOf(0.1, 0.2)
	blocks[1].Showing[Doubled] = Tally{}
	blocks[0].Showing[Doubled] = Tally{}
	if _, err := Intervals(blocks); !errors.Is(err, errEmptyResample) {
		t.Fatalf("err = %v, want %v", err, errEmptyResample)
	}
}
