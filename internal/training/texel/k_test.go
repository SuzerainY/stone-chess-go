package texel

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const kTolerance = 1e-3

func TestFitKRecoversTheScaleOfSoftLabels(t *testing.T) {
	source := chess.NumberedSplitMix(5, 2)
	truth := randomParams(&source, weightCap)
	if got := FitK(syntheticSet(5, &truth), &truth); math.Abs(got/trueK-1) > kTolerance {
		t.Errorf("K = %g, want %g", got, trueK)
	}
}
