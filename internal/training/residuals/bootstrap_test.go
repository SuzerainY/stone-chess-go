package residuals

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

const everyPattern = PatternSet(1<<NumPatterns - 1)

func blocksOf(residuals ...float64) []Stats {
	blocks := make([]Stats, len(residuals))
	for i, r := range residuals {
		for p := range NumPatterns {
			blocks[i].Patterns[p].Showing.add(sideResidual{residual: r, weight: 1})
			blocks[i].Patterns[p].Without.add(sideResidual{residual: -r, weight: 1})
		}
	}
	return blocks
}

func TestIntervalsOfIdenticalBlocksCollapseToTheirMean(t *testing.T) {
	intervals, err := Intervals(blocksOf(-0.25, -0.25, -0.25), everyPattern)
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
	intervals, err := Intervals(blocksOf(-1, 1, -1, 1), everyPattern)
	if err != nil {
		t.Fatal(err)
	}
	if i := intervals[Isolated]; i.Low < -1 || i.High > 1 || !i.Contains(0) {
		t.Fatalf("interval %v, want within [-1, 1] and holding 0", i)
	}
}

func TestIntervalsRefuseAResampleWithoutAPatternsSide(t *testing.T) {
	blocks := blocksOf(0.1, 0.2)
	blocks[1].Patterns[Doubled] = PatternStats{}
	blocks[0].Patterns[Doubled] = PatternStats{}
	if _, err := Intervals(blocks, everyPattern); !errors.Is(err, errEmptyResample) {
		t.Fatalf("err = %v, want %v", err, errEmptyResample)
	}
}

func TestIntervalsIgnorePatternsNotChosen(t *testing.T) {
	blocks := blocksOf(0.1, 0.2)
	blocks[1].Patterns[RookOpen] = PatternStats{}
	blocks[0].Patterns[RookOpen] = PatternStats{}
	chosen := PatternSet(0).with(Isolated).with(Doubled)
	intervals, err := Intervals(blocks, chosen)
	if err != nil {
		t.Fatal(err)
	}
	every, err := Intervals(blocksOf(0.1, 0.2), everyPattern)
	if err != nil {
		t.Fatal(err)
	}
	for p := range chosen.All() {
		if intervals[p] != every[p] {
			t.Errorf("%v: %v chosen with others, %v chosen alone", p, every[p], intervals[p])
		}
	}
}
