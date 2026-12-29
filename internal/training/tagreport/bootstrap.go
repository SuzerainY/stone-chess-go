package tagreport

import (
	"math"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
)

const (
	Resamples       = 1000
	ResampleSeed    = 1
	tailPerMille    = 25
	perMille        = 1000
	overallEstimate = positiontags.NumTags
)

type interval struct {
	low, high float64
}

type Weights [Buckets]float64

type estimator func(w *Weights, out []float64)

func DrawWeights(source *chess.SplitMix, w *Weights) {
	*w = Weights{}
	for range Buckets {
		w[source.Below(Buckets)]++
	}
}

func UnitWeights() *Weights {
	var w Weights
	for b := range w {
		w[b] = 1
	}
	return &w
}

func bootstrap(n int, estimate estimator) []interval {
	source := chess.SplitMix(ResampleSeed)
	draws := make([][]float64, n)
	out := make([]float64, n)
	var w Weights
	for range Resamples {
		DrawWeights(&source, &w)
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

func weightedCounts(w *Weights, counts *[Buckets]tagCounts, out []float64) {
	clear(out)
	for b := range counts {
		for t, n := range counts[b] {
			out[t] += w[b] * float64(n)
		}
	}
}

func weightedSum(w *Weights, xs *[Buckets]int) float64 {
	sum := 0.0
	for b, x := range xs {
		sum += w[b] * float64(x)
	}
	return sum
}

func (t *Tally) shares(w *Weights, out []float64) {
	weightedCounts(w, &t.tags, out)
	total := weightedSum(w, &t.positions)
	for i := range out {
		out[i] /= total
	}
}

func (v *valueSums) means(w *Weights, out []float64) {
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

func (v *valueSums) differences(w *Weights, out []float64) {
	v.means(w, out)
	for t := range positiontags.NumTags {
		out[t] -= out[overallEstimate]
	}
}
