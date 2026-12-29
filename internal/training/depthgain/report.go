package depthgain

import (
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
)

const (
	numFifths = 5
	allHalves = NumHalves
	meanTail  = 0.025
)

type Report struct {
	Positions         [NumHalves + 1]float64
	MeanGain          [NumHalves + 1]float64
	MeanLow, MeanHigh float64
	Gainful           bool
	Margin            float64
	Rankings          []Ranking
	Chosen            []positiontags.Tag
	TopTooWide        bool
	Top               positiontags.Tag
	TopCoverage       float64
	Coverage          [NumHalves + 1]float64
	Trained           bool
	Tests             []Test
	side              *[positiontags.NumTags + 1]sideSums
	fifths            [numFifths + 1]int
}

func (t *Tally) Analyse() *Report {
	r := &Report{side: &t.side, fifths: fifthEdges(&t.side[overall].swing)}
	points := r.count(t)
	r.MeanLow, r.MeanHigh = t.meanInterval(r.MeanGain[allHalves])
	r.Gainful = r.MeanLow > 0
	r.Margin = marginShare * r.MeanGain[allHalves]
	for _, tag := range specificTags() {
		r.Rankings = append(r.Rankings, newRanking(tag, points[Finding].estimate(tag), r.Positions[Finding]))
	}
	r.confirm(&t.halves[Confirming], points[Confirming])
	if r.Gainful {
		r.chooseTypes(&t.halves[Finding])
	} else {
		r.judgeNothing()
	}
	r.cover(t)
	return r
}

func (r *Report) count(t *Tally) [NumHalves]*weighted {
	var points [NumHalves]*weighted
	for h := range NumHalves {
		points[h] = new(weighted)
		t.halves[h].weigh(tagreport.UnitWeights(), specificTags(), points[h])
		total := points[h].positions()
		r.Positions[h], r.MeanGain[h] = total.n, total.gain/total.n
	}
	r.Positions[allHalves] = r.Positions[Finding] + r.Positions[Confirming]
	r.MeanGain[allHalves] = (r.MeanGain[Finding]*r.Positions[Finding] +
		r.MeanGain[Confirming]*r.Positions[Confirming]) / r.Positions[allHalves]
	return points
}

type bucketSums [tagreport.Buckets]sums

func (t *Tally) bucketTotals() *bucketSums {
	var totals bucketSums
	for h := range t.halves {
		for b := range totals {
			for _, cell := range t.halves[h].all[b] {
				totals[b].addWeighted(cell, 1)
			}
		}
	}
	return &totals
}

func (totals *bucketSums) weightedTotal(w *tagreport.Weights) sums {
	var total sums
	for b, weight := range w {
		total.addWeighted(totals[b], weight)
	}
	return total
}

func (t *Tally) meanInterval(mean float64) (float64, float64) {
	source := chess.SplitMix(tagreport.ResampleSeed)
	totals := t.bucketTotals()
	var w tagreport.Weights
	means := make([]float64, tagreport.Resamples)
	for i := range means {
		tagreport.DrawWeights(&source, &w)
		total := totals.weightedTotal(&w)
		means[i] = total.gain / total.n
	}
	half := quantile(meanTail) * spread(means)
	return mean - half, mean + half
}

func (r *Report) chooseTypes(finding *halfTally) {
	r.Chosen = choose(r.Rankings, finding, r.Positions[Finding], r.Margin)
	holm(r.Tests)
	i := slices.IndexFunc(r.Rankings, func(x Ranking) bool { return x.Rank == 1 })
	if i < 0 || r.Rankings[i].Status != BeyondCoverage {
		return
	}
	r.TopTooWide, r.Top = true, r.Rankings[i].Tag
	r.TopCoverage = covered(finding, positiontags.Set(1)<<r.Top) / r.Positions[Finding]
}

func (r *Report) judgeNothing() {
	for i := range r.Rankings {
		r.Rankings[i].Status = NoMeanGain
	}
	judgeNone(r.Tests)
}

func (r *Report) cover(t *Tally) {
	chosen := setOf(r.Chosen)
	var all float64
	for h := range NumHalves {
		n := covered(&t.halves[h], chosen)
		r.Coverage[h] = n / r.Positions[h]
		all += n
	}
	r.Coverage[allHalves] = all / r.Positions[allHalves]
	r.Trained = r.Coverage[allHalves] >= minTrainedCoverage
}

func (r *Report) confirm(confirming *halfTally, point *weighted) {
	var tags []positiontags.Tag
	for _, f := range r.Rankings {
		if f.eligible {
			tags = append(tags, f.Tag)
		}
	}
	errs := standardErrors(confirming, tags)
	for i, tag := range tags {
		r.Tests = append(r.Tests, newTest(tag, point.estimate(tag).beyond, errs[i], r.Margin))
	}
}

func fifthEdges(swing *[SwingBins]sums) [numFifths + 1]int {
	total := 0.0
	for _, s := range swing {
		total += s.n
	}
	edges := [numFifths + 1]int{numFifths: SwingBins}
	cumulative, next := 0.0, 1
	for bin, s := range swing {
		cumulative += s.n
		for next < numFifths && cumulative >= float64(next)*total/numFifths {
			edges[next] = bin + 1
			next++
		}
	}
	return edges
}
