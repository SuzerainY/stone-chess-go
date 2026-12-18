package chess

import (
	"slices"
	"testing"
)

func TestSplitMixMatchesThePublishedSequenceFromSeedZero(t *testing.T) {
	var s SplitMix
	for i, want := range []uint64{0xe220a8397b1dcdaf, 0x6e789e6aa1b965f4, 0x06c45d188009454f} {
		if got := s.Next(); got != want {
			t.Fatalf("output %d = %#016x, want %#016x", i, got, want)
		}
	}
}

func TestNumberedStreamsOfDifferentNumbersAndSeedsStartDifferently(t *testing.T) {
	const seeds, numbers = 4, 1000
	firsts := make([]uint64, 0, seeds*numbers)
	for seed := range uint64(seeds) {
		for number := range uint64(numbers) {
			source := NumberedSplitMix(seed, number)
			firsts = append(firsts, source.Next())
		}
	}
	slices.Sort(firsts)
	if distinct := len(slices.Compact(firsts)); distinct != seeds*numbers {
		t.Fatalf("%d streams start with %d different numbers", seeds*numbers, distinct)
	}
}

func TestANumberedStreamIsAPureFunctionOfSeedAndNumber(t *testing.T) {
	first, second := NumberedSplitMix(1, 9), NumberedSplitMix(1, 9)
	if first.Next() != second.Next() {
		t.Fatal("one seed and number gave two sequences")
	}
}

func TestBelowDrawsEveryValueBelowNAboutEquallyOften(t *testing.T) {
	const n, draws, tolerance = 7, 70_000, 500
	source := SplitMix(1)
	var counts [n]int
	for range draws {
		counts[source.Below(n)]++
	}
	for v, count := range counts {
		if want := draws / n; count < want-tolerance || count > want+tolerance {
			t.Errorf("%d was drawn %d times in %d, want about %d", v, count, draws, want)
		}
	}
}

func TestBelowOneIsAlwaysZero(t *testing.T) {
	source := SplitMix(1)
	for range 100 {
		if got := source.Below(1); got != 0 {
			t.Fatalf("Below(1) = %d, want 0", got)
		}
	}
}
