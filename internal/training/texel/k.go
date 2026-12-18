package texel

import "math"

const (
	kLow       = 1e-4
	kHigh      = 1e-1
	kSteps     = 60
	goldenCut  = 0.6180339887498949
	halfSpread = 2
)

func FitK(s *Set, p *Params) float64 {
	scores := make([]float64, s.Len())
	for i := range scores {
		scores[i] = s.score(i, p)
	}
	lossAt := func(logK float64) float64 {
		return squaredMiss(scores, s.results, math.Exp(logK))
	}
	low, high := math.Log(kLow), math.Log(kHigh)
	for range kSteps {
		left, right := high-goldenCut*(high-low), low+goldenCut*(high-low)
		if lossAt(left) < lossAt(right) {
			high = right
		} else {
			low = left
		}
	}
	return math.Exp((low + high) / halfSpread)
}

func squaredMiss(scores, results []float64, k float64) float64 {
	total := 0.0
	for i, score := range scores {
		miss := sigmoid(k, score) - results[i]
		total += miss * miss
	}
	return total / float64(len(scores))
}
