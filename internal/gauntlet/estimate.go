package gauntlet

import (
	"errors"
	"math"
)

const (
	pentaSize     = 5
	eloScale      = 400
	z95           = 1.96
	bracketSpan   = 4000
	bisectSteps   = 200
	gamesPerPair  = 2
	halfPoint     = 0.5
	minPairsToFit = 2
	unitScale     = 1
)

var (
	errNoFiniteEstimate = errors.New("no finite rating fits a score of 0% or 100% over all anchors")
	errTooFewPairs      = errors.New("want at least two pairs against every anchor")
)

var logisticSlope = math.Ln10 / eloScale

type penta [pentaSize]int

type sample struct {
	rating float64
	margin float64
	pairs  penta
}

type anchorFit struct {
	expected float64
	weight   float64
	z        float64
}

type fit struct {
	rating    float64
	seGames   float64
	seAnchors float64
	anchors   []anchorFit
}

func (p penta) count() int {
	n := 0
	for _, k := range p {
		n += k
	}
	return n
}

func (p penta) points() float64 {
	sum := 0.0
	for halfPoints, k := range p {
		sum += float64(halfPoints*k) * halfPoint
	}
	return sum
}

func (p penta) variance() float64 {
	m := float64(p.count())
	mean := p.points() / m
	sum := 0.0
	for halfPoints, k := range p {
		d := float64(halfPoints)*halfPoint - mean
		sum += float64(k) * d * d
	}
	return sum / (m - 1)
}

func (s sample) games() float64 {
	return float64(gamesPerPair * s.pairs.count())
}

func (s sample) score() float64 {
	return s.pairs.points() / s.games()
}

func (s sample) performance() float64 {
	sc := s.score()
	return s.rating + eloScale*math.Log10(sc/(1-sc))
}

func (s sample) z(expected float64) float64 {
	return (s.pairs.points() - s.games()*expected) / math.Sqrt(float64(s.pairs.count())*s.pairs.variance())
}

func expectedScore(anchor, rating, scale float64) float64 {
	return 1 / (1 + math.Pow(10, scale*(anchor-rating)/eloScale))
}

func fitRating(samples []sample) (fit, error) {
	if err := fittable(samples); err != nil {
		return fit{}, err
	}
	r := solve(samples, unitScale)
	f := fit{rating: r, anchors: make([]anchorFit, len(samples))}
	information, spread, anchorVar := 0.0, 0.0, 0.0
	for i, s := range samples {
		p := expectedScore(s.rating, r, unitScale)
		f.anchors[i] = anchorFit{expected: p, weight: s.games() * p * (1 - p), z: s.z(p)}
		information += f.anchors[i].weight
		spread += float64(s.pairs.count()) * s.pairs.variance()
	}
	for i, s := range samples {
		f.anchors[i].weight /= information
		sd := f.anchors[i].weight * s.margin / z95
		anchorVar += sd * sd
	}
	f.seGames = math.Sqrt(spread) / (logisticSlope * information)
	f.seAnchors = math.Sqrt(anchorVar)
	return f, nil
}

func fittable(samples []sample) error {
	points, games := 0.0, 0.0
	for _, s := range samples {
		if s.pairs.count() < minPairsToFit {
			return errTooFewPairs
		}
		points += s.pairs.points()
		games += s.games()
	}
	if points == 0 || points == games {
		return errNoFiniteEstimate
	}
	return nil
}

func solve(samples []sample, scale float64) float64 {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, s := range samples {
		lo, hi = math.Min(lo, s.rating-bracketSpan/scale), math.Max(hi, s.rating+bracketSpan/scale)
	}
	for range bisectSteps {
		mid := (lo + hi) / 2
		if surplus(samples, mid, scale) > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

func surplus(samples []sample, rating, scale float64) float64 {
	sum := 0.0
	for _, s := range samples {
		sum += s.pairs.points() - s.games()*expectedScore(s.rating, rating, scale)
	}
	return sum
}

func (f fit) total95() float64 {
	return z95 * math.Hypot(f.seGames, f.seAnchors)
}

func (f fit) games95() float64 {
	return z95 * f.seGames
}
