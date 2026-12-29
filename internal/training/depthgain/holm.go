package depthgain

import (
	"cmp"
	"math"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
)

type Outcome uint8

const (
	GainsMore Outcome = iota
	GainsLess
	LikeContext
	NotSettled
	NotJudged
	NumOutcomes
)

const familyTail = 0.025

var outcomeNames = [NumOutcomes]string{
	GainsMore: "gains more", GainsLess: "gains less", LikeContext: "like its context", NotSettled: "not settled",
	NotJudged: "not judged: no mean gain",
}

func (o Outcome) String() string {
	return outcomeNames[o]
}

type Test struct {
	Tag           positiontags.Tag
	Beyond, Error float64
	P, Tail       float64
	Low, High     float64
	Outcome       Outcome
	candidate     Outcome
}

func upperTail(z float64) float64 {
	return math.Erfc(z/math.Sqrt2) / 2
}

func quantile(tail float64) float64 {
	return math.Sqrt2 * math.Erfinv(1-2*tail)
}

func newTest(t positiontags.Tag, beyond, standardError, margin float64) Test {
	x := Test{Tag: t, Beyond: beyond, Error: standardError}
	more := upperTail((beyond - margin) / standardError)
	less := upperTail((-margin - beyond) / standardError)
	like := max(upperTail((beyond+margin)/standardError), upperTail((margin-beyond)/standardError))
	x.candidate, x.P = NotSettled, 1
	for o, p := range [LikeContext + 1]float64{GainsMore: more, GainsLess: less, LikeContext: like} {
		if p < x.P {
			x.candidate, x.P = Outcome(o), p
		}
	}
	return x
}

func holm(tests []Test) {
	slices.SortStableFunc(tests, func(a, b Test) int { return cmp.Compare(a.P, b.P) })
	settling := true
	for i := range tests {
		x := &tests[i]
		x.Tail = familyTail / float64(len(tests)-i)
		settling = settling && x.P <= x.Tail
		x.Outcome = [2]Outcome{NotSettled, x.candidate}[indicator(settling)]
		x.setInterval()
	}
}

func judgeNone(tests []Test) {
	for i := range tests {
		x := &tests[i]
		x.P, x.Tail, x.Outcome = math.NaN(), familyTail, NotJudged
		x.setInterval()
	}
}

func (x *Test) setInterval() {
	half := quantile(x.Tail) * x.Error
	x.Low, x.High = x.Beyond-half, x.Beyond+half
}

func standardErrors(h *halfTally, tags []positiontags.Tag) []float64 {
	source := chess.SplitMix(tagreport.ResampleSeed)
	var w tagreport.Weights
	var x weighted
	draws := make([][]float64, len(tags))
	for range tagreport.Resamples {
		tagreport.DrawWeights(&source, &w)
		h.weigh(&w, tags, &x)
		for i, t := range tags {
			if beyond := x.estimate(t).beyond; !math.IsNaN(beyond) {
				draws[i] = append(draws[i], beyond)
			}
		}
	}
	errs := make([]float64, len(tags))
	for i, xs := range draws {
		errs[i] = spread(xs)
	}
	return errs
}

func spread(xs []float64) float64 {
	mean := 0.0
	for _, x := range xs {
		mean += x
	}
	mean /= float64(len(xs))
	squares := 0.0
	for _, x := range xs {
		squares += (x - mean) * (x - mean)
	}
	return math.Sqrt(squares / float64(len(xs)-1))
}
