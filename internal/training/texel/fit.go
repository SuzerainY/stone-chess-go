package texel

import (
	"math"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	beta1       = 0.9
	beta2       = 0.999
	adamEpsilon = 1e-8
	pullSlope   = 2
)

var (
	pulls = [...]float64{0, 1e-9, 3e-9, 1e-8, 3e-8, 1e-7, 1e-6}
	free  = newFree()
)

func newFree() Params {
	var f Params
	for k := range f {
		if !eval.Pinned(k) {
			f[k] = 1
		}
	}
	return f
}

type Fit struct {
	K       float64
	Epochs  int
	Rate    float64
	Workers int
}

type Result struct {
	Pull     float64
	Weights  eval.Weights
	Train    float64
	HeldOut  float64
	Exact    float64
	Failures []string
}

func ParamsOf(w *eval.Weights) Params {
	var p Params
	for k := range p {
		p[k] = float64(w[k])
	}
	return p
}

func Rounded(p *Params) eval.Weights {
	var w eval.Weights
	for k, x := range p {
		w[k] = int(math.Round(x))
	}
	return w
}

func (f *Fit) Run(train *Set, start, moving *Params, pull float64) Params {
	anchor := *start
	centre(&anchor)
	p := anchor
	a := newAdam()
	for epoch := range f.Epochs {
		g := train.sums(f.K, &p, f.Workers).gradient
		for k := range g {
			g[k] = (g[k] + pullSlope*pull*(p[k]-anchor[k])) * moving[k]
		}
		a.step(&p, &g, f.Rate*(1-float64(epoch)/float64(f.Epochs)))
		project(&p)
		centre(&p)
	}
	return p
}

func centre(p *Params) {
	eval.Centre((*[eval.NumTuned]float64)(p))
}

func (f *Fit) Results(train, heldOut *Set, start *Params, s Scope) []Result {
	moving := s.moving()
	results := make([]Result, len(pulls))
	for i, pull := range pulls {
		p := f.Run(train, start, &moving, pull)
		results[i] = f.result(train, heldOut, &p, pull)
	}
	return results
}

func (f *Fit) result(train, heldOut *Set, p *Params, pull float64) Result {
	w := Rounded(p)
	rounded := ParamsOf(&w)
	return Result{
		Pull: pull, Weights: w,
		Train: train.Loss(f.K, &rounded, f.Workers), HeldOut: heldOut.Loss(f.K, &rounded, f.Workers),
	}
}

func Best(results []Result) (Result, bool) {
	best, found := Result{}, false
	for i := range results {
		r := &results[i]
		if len(r.Failures) == 0 && (!found || r.Exact < best.Exact) {
			best, found = *r, true
		}
	}
	return best, found
}

type adam struct {
	mean, square Params
	beta1Power   float64
	beta2Power   float64
}

func newAdam() adam {
	return adam{beta1Power: 1, beta2Power: 1}
}

func (a *adam) step(p, g *Params, rate float64) {
	a.beta1Power *= beta1
	a.beta2Power *= beta2
	for k := range p {
		a.mean[k] = beta1*a.mean[k] + (1-beta1)*g[k]
		a.square[k] = beta2*a.square[k] + (1-beta2)*g[k]*g[k]
		mean, square := a.mean[k]/(1-a.beta1Power), a.square[k]/(1-a.beta2Power)
		p[k] -= rate * mean / (math.Sqrt(square) + adamEpsilon)
	}
}
