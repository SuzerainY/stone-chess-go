package openings

import (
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

func TestDrawUntilIsUniformAmongTheAcceptedChoices(t *testing.T) {
	const draws, choices, tolerance = 30_000, 10, 500
	even := func(n int) bool { return n%2 == 0 }
	source := chess.SplitMix(testSeed)
	counts := make([]int, choices)
	for range draws {
		counts[drawUntil(&source, oneToEach(choices), even)]++
	}
	for n, drawn := range counts {
		want := 0
		if even(n) {
			want = draws * 2 / choices
		}
		if drawn < want-tolerance || drawn > want+tolerance {
			t.Errorf("%d was drawn %d times in %d, want about %d", n, drawn, draws, want)
		}
	}
}

func TestDrawUntilTriesEachChoiceOnce(t *testing.T) {
	const choices = 10
	source := chess.SplitMix(testSeed)
	for range 100 {
		tried := make([]int, choices)
		last := func(n int) bool {
			tried[n]++
			return n == choices-1
		}
		if got := drawUntil(&source, oneToEach(choices), last); got != choices-1 {
			t.Fatalf("drew %d, want the only accepted choice %d", got, choices-1)
		}
		for n, times := range tried {
			if times > 1 {
				t.Fatalf("%d was tried %d times", n, times)
			}
		}
	}
}

func oneToEach(n int) []int {
	choices := make([]int, n)
	for i := range choices {
		choices[i] = i
	}
	return choices
}
