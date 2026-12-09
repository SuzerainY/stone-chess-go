package gauntlet

import (
	"errors"
	"math"
)

const (
	minScale          = 0.3
	maxScale          = 2
	goldenSteps       = 60
	minRatingsToScale = 3
)

var errTooFewRatings = errors.New("the scale fit needs at least three different anchor ratings")

var invGoldenRatio = (math.Sqrt(5) - 1) / 2

type scaleFit struct {
	scale  float64
	rating float64
	z      []float64
}

func fitScale(samples []sample) (scaleFit, error) {
	if distinctRatings(samples) < minRatingsToScale {
		return scaleFit{}, errTooFewRatings
	}
	scale := goldenMax(func(s float64) float64 { return profileLogLikelihood(samples, s) }, minScale, maxScale)
	f := scaleFit{scale: scale, rating: solve(samples, scale), z: make([]float64, len(samples))}
	for i, s := range samples {
		f.z[i] = s.z(expectedScore(s.rating, f.rating, scale))
	}
	return f, nil
}

func distinctRatings(samples []sample) int {
	seen := map[float64]bool{}
	for _, s := range samples {
		seen[s.rating] = true
	}
	return len(seen)
}

func profileLogLikelihood(samples []sample, scale float64) float64 {
	r := solve(samples, scale)
	sum := 0.0
	for _, s := range samples {
		p := expectedScore(s.rating, r, scale)
		points := s.pairs.points()
		sum += points*math.Log(p) + (s.games()-points)*math.Log1p(-p)
	}
	return sum
}

func goldenMax(f func(float64) float64, lo, hi float64) float64 {
	c, d := hi-invGoldenRatio*(hi-lo), lo+invGoldenRatio*(hi-lo)
	fc, fd := f(c), f(d)
	for range goldenSteps {
		if fc > fd {
			hi, d, fd = d, c, fc
			c = hi - invGoldenRatio*(hi-lo)
			fc = f(c)
		} else {
			lo, c, fc = c, d, fd
			d = lo + invGoldenRatio*(hi-lo)
			fd = f(d)
		}
	}
	return (lo + hi) / 2
}
