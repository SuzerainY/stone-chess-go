package openings

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const testSeed = 1

func TestEveryChoiceIsDrawnAboutEquallyOften(t *testing.T) {
	const draws, tolerance = 30_000, 500
	source := chess.SplitMix(testSeed)
	counts := map[int]int{}
	for range draws {
		counts[drawFrom(&source, lineLengths)]++
	}
	for _, length := range lineLengths {
		if want := draws / len(lineLengths); counts[length] < want-tolerance || counts[length] > want+tolerance {
			t.Errorf("%d was drawn %d times in %d, want about %d", length, counts[length], draws, want)
		}
	}
}

func TestDraftsOfDifferentNumbersAndSeedsStartDifferently(t *testing.T) {
	const seeds, numbers = 4, 1000
	firsts := make([]uint64, 0, seeds*numbers)
	for seed := range uint64(seeds) {
		for number := range uint64(numbers) {
			source := draftSource(seed, number)
			firsts = append(firsts, source.Next())
		}
	}
	slices.Sort(firsts)
	if distinct := len(slices.Compact(firsts)); distinct != seeds*numbers {
		t.Fatalf("%d drafts start with %d different numbers", seeds*numbers, distinct)
	}
}

func TestDraftSourceIsAPureFunctionOfSeedAndNumber(t *testing.T) {
	first, second := draftSource(testSeed, 9), draftSource(testSeed, 9)
	if first.Next() != second.Next() {
		t.Fatal("one seed and number gave two sequences")
	}
}
