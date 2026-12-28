package texel

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	trueK          = 0.006
	syntheticRows  = 6000
	rowNonzeros    = 8
	coefficientCap = 2
	weightCap      = 150
	startNoise     = 30
	recovered      = 1.0
	fitEpochs      = 600
	fitRate        = 2
	testWorkers    = 3
	strongPull     = 1
	finiteStep     = 1e-3
	slopeTolerance = 1e-9
)

var (
	everyWeight = Whole()
	everything  = everyWeight.moving()
)

func randomParams(source *chess.SplitMix, limit int) Params {
	var p Params
	for k := range p {
		p[k] = float64(source.Below(2*limit+1) - limit)
	}
	return p
}

func centred(p *Params) Params {
	c := *p
	centre(&c)
	return c
}

func ordered(p *Params) Params {
	c := *p
	project(&c)
	centre(&c)
	return c
}

func syntheticSet(seed uint64, truth *Params) *Set {
	source := chess.NumberedSplitMix(seed, 0)
	s := NewSet()
	for range syntheticRows {
		var c eval.Coefficients
		for range rowNonzeros {
			c[source.Below(eval.NumTuned)] = float64(source.Below(2*coefficientCap+1) - coefficientCap)
		}
		s.Add(&c, 0)
		s.results[s.Len()-1] = sigmoid(trueK, s.score(s.Len()-1, truth))
	}
	return s
}

func testFit() Fit {
	return Fit{K: trueK, Epochs: fitEpochs, Rate: fitRate, Workers: testWorkers}
}

func plusNoise(p *Params, seed uint64) Params {
	source := chess.NumberedSplitMix(seed, 1)
	noise := randomParams(&source, startNoise)
	var out Params
	for k := range out {
		out[k] = p[k] + noise[k]
	}
	return out
}

func TestAFitRecoversTheWeightsBehindSoftLabels(t *testing.T) {
	source := chess.NumberedSplitMix(1, 2)
	raw := randomParams(&source, weightCap)
	truth := ordered(&raw)
	start := plusNoise(&truth, 1)
	f := testFit()
	got := f.Run(syntheticSet(1, &truth), &start, &everything, 0)
	for k := range got {
		if math.Abs(got[k]-truth[k]) > recovered {
			t.Errorf("weight %d fitted to %.2f, truth %v, start %v", k, got[k], truth[k], start[k])
		}
	}
}

func TestAStrongPullKeepsTheStartingWeights(t *testing.T) {
	source := chess.NumberedSplitMix(2, 2)
	truth := randomParams(&source, weightCap)
	noisy := plusNoise(&truth, 2)
	start := ordered(&noisy)
	f := testFit()
	got := f.Run(syntheticSet(2, &truth), &start, &everything, strongPull)
	anchor := centred(&start)
	for k := range got {
		if math.Abs(got[k]-anchor[k]) > recovered {
			t.Errorf("weight %d moved from %v to %.2f under a strong pull", k, anchor[k], got[k])
		}
	}
}

func TestAFitNeverMovesAPinnedWeight(t *testing.T) {
	source := chess.NumberedSplitMix(4, 2)
	truth := randomParams(&source, weightCap)
	raw := plusNoise(&truth, 4)
	start := centred(&raw)
	f := testFit()
	got := f.Run(syntheticSet(4, &truth), &start, &everything, 0)
	for k := range got {
		if eval.Pinned(k) && got[k] != 0 {
			t.Errorf("pinned weight %s fitted to %v", eval.WeightIdentifier(k), got[k])
		}
	}
}

func TestTheGradientIsTheLossesSlope(t *testing.T) {
	source := chess.NumberedSplitMix(3, 2)
	truth := randomParams(&source, weightCap)
	s := syntheticSet(3, &truth)
	p := plusNoise(&truth, 3)
	gradient := s.sums(trueK, &p, testWorkers).gradient
	for k := range p {
		up, down := p, p
		up[k] += finiteStep
		down[k] -= finiteStep
		slope := (s.Loss(trueK, &up, testWorkers) - s.Loss(trueK, &down, testWorkers)) / (2 * finiteStep)
		if math.Abs(slope-gradient[k]) > slopeTolerance {
			t.Errorf("weight %d: gradient %g, slope %g", k, gradient[k], slope)
		}
	}
}

func TestTheSumsAreTheSameForAnyNumberOfWorkers(t *testing.T) {
	source := chess.NumberedSplitMix(4, 2)
	truth := randomParams(&source, weightCap)
	s := syntheticSet(4, &truth)
	p := plusNoise(&truth, 4)
	if one, many := s.sums(trueK, &p, 1), s.sums(trueK, &p, 2*testWorkers); one != many {
		t.Errorf("one worker gives %v, several %v", one.loss, many.loss)
	}
}

func TestTheBestResultHasTheLowestExactLossAmongThoseThatPassTheChecks(t *testing.T) {
	failed := []string{"material"}
	results := []Result{
		{Pull: 0, Exact: 0.05, Failures: failed}, {Pull: 1, Exact: 0.2}, {Pull: 2, Exact: 0.1}, {Pull: 3, Exact: 0.3},
	}
	if got, found := Best(results); !found || got.Pull != 2 {
		t.Errorf("best pull %v, found %v, want 2", got.Pull, found)
	}
	if _, found := Best(results[:1]); found {
		t.Error("a result that fails a check was chosen")
	}
}

func TestRoundingGivesTheNearestWeights(t *testing.T) {
	var p Params
	p[0], p[1], p[2] = 2.4, -2.6, 0.5
	w := Rounded(&p)
	if w[0] != 2 || w[1] != -3 || w[2] != 1 || w[eval.NumTuned] != 0 {
		t.Errorf("rounded to %v", w[:3])
	}
}

func TestAdamsFirstStepMovesEachWeightByTheRateAgainstItsGradient(t *testing.T) {
	source := chess.NumberedSplitMix(10, 2)
	g := randomParams(&source, weightCap)
	var p Params
	a := newAdam()
	a.step(&p, &g, fitRate)
	for k := range p {
		if want := -fitRate * float64(sign(g[k])); math.Abs(p[k]-want) > slopeTolerance*weightCap {
			t.Errorf("weight %d with gradient %v stepped to %v, want %v", k, g[k], p[k], want)
		}
	}
}

func sign(x float64) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	default:
		return 0
	}
}
