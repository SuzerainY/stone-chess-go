package shelter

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
		{40, lowPerMille, 0},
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
		for range 2 {
			blocks[i].Add(Side{true, patternsOf(AdvancedOne, AdvancedTwo, MissingShield, OpenFile, Storm,
				UncastledCentre)}, r)
		}
	}
	return blocks
}

func TestIntervalsOfEqualBlocksAreTheirMean(t *testing.T) {
	intervals, err := Intervals(blocksOf(-0.25, -0.25, -0.25))
	if err != nil {
		t.Fatal(err)
	}
	for p, i := range intervals {
		if i != (Interval{-0.25, -0.25}) || !i.BelowZero() {
			t.Errorf("%v: %+v, want [-0.25, -0.25] below 0", Pattern(p), i)
		}
	}
}

func TestIntervalsSpanTheBlocksMeans(t *testing.T) {
	blocks := blocksOf(-0.5, 0.25, -0.25, 0.5, 0, -0.125, 0.125, 0.375, -0.375, 0)
	first, err := Intervals(blocks)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Intervals(blocks)
	if err != nil {
		t.Fatal(err)
	}
	if first != again {
		t.Fatalf("two runs differ: %+v and %+v", first, again)
	}
	i := first[AdvancedOne]
	if i.Low >= 0 || i.High <= 0 || i.Low < -0.5 || i.High > 0.5 || i.BelowZero() {
		t.Fatalf("interval %+v, want one around 0 within the blocks' means", i)
	}
}

func TestIntervalsRefuseAPatternAResampleCannotMeasure(t *testing.T) {
	blocks := blocksOf(-0.25, 0.25)
	blocks[0].Showing[Storm] = Tally{}
	if _, err := Intervals(blocks); !errors.Is(err, errEmptyResample) {
		t.Fatalf("err = %v, want %v", err, errEmptyResample)
	}
	if _, err := Intervals(nil); !errors.Is(err, errEmptyResample) {
		t.Fatalf("no blocks: err = %v, want %v", err, errEmptyResample)
	}
}
