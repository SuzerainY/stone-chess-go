package tagreport

import (
	"math"
	"slices"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/training/positiontags"
)

const (
	resamples       = 1000
	resampleSeed    = 1
	tailPerMille    = 25
	perMille        = 1000
	overallEstimate = positiontags.NumTags
)

type interval struct {
	low, high float64
}

type weights [Buckets]float64

type estimator func(w *weights, out []float64)

func drawWeights(source *chess.SplitMix, w *weights) {
	*w = weights{}
	for range Buckets {
		w[source.Below(Buckets)]++
	}
}

func unitWeights() *weights {
	var w weights
	for b := range w {
		w[b] = 1
	}
	return &w
}

func bootstrap(n int, estimate estimator) []interval {
	source := chess.SplitMix(resampleSeed)
	draws := make([][]float64, n)
	out := make([]float64, n)
	var w weights
	for range resamples {
		drawWeights(&source, &w)
		estimate(&w, out)
		for i, x := range out {
			draws[i] = append(draws[i], x)
		}
	}
	intervals := make([]interval, n)
	for i := range draws {
		intervals[i] = percentiles(draws[i])
	}
	return intervals
}

func percentiles(xs []float64) interval {
	slices.Sort(xs)
	for len(xs) > 0 && math.IsNaN(xs[0]) {
		xs = xs[1:]
	}
	if len(xs) == 0 {
		return interval{math.NaN(), math.NaN()}
	}
	low := len(xs) * tailPerMille / perMille
	return interval{xs[low], xs[len(xs)-1-low]}
}

func weightedCounts(w *weights, counts *[Buckets]tagCounts, out []float64) {
	clear(out)
	for b := range counts {
		for t, n := range counts[b] {
			out[t] += w[b] * float64(n)
		}
	}
}

func weightedSum(w *weights, xs *[Buckets]int) float64 {
	sum := 0.0
	for b, x := range xs {
		sum += w[b] * float64(x)
	}
	return sum
}

func (t *Tally) shares(w *weights, out []float64) {
	weightedCounts(w, &t.tags, out)
	total := weightedSum(w, &t.positions)
	for i := range out {
		out[i] /= total
	}
}

func (v *valueSums) means(w *weights, out []float64) {
	var counts [positiontags.NumTags]float64
	weightedCounts(w, &v.tags, counts[:])
	clear(out)
	for b := range v.tagSums {
		for t, sum := range v.tagSums[b] {
			out[t] += w[b] * sum
		}
	}
	for t := range counts {
		out[t] /= counts[t]
	}
	overall := 0.0
	for b, sum := range &v.sum {
		overall += w[b] * sum
	}
	out[overallEstimate] = overall / weightedSum(w, &v.positions)
}

func (v *valueSums) differences(w *weights, out []float64) {
	v.means(w, out)
	for t := range positiontags.NumTags {
		out[t] -= out[overallEstimate]
	}
}
