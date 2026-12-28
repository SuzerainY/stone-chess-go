package openings

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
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
