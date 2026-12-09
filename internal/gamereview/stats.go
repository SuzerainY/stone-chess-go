package gamereview

import (
	"math"
	"slices"
)

const (
	eloScale    = 400
	z95         = 1.959964
	halfPoint   = 0.5
	percentBase = 100
)

type tally struct {
	wins, draws, losses int
}

func (t *tally) add(result string) {
	switch result {
	case resultWin:
		t.wins++
	case resultDraw:
		t.draws++
	case resultLoss:
		t.losses++
	}
}

func (t *tally) games() int {
	return t.wins + t.draws + t.losses
}

func (t *tally) score() float64 {
	return (float64(t.wins) + halfPoint*float64(t.draws)) / float64(t.games())
}

func (t *tally) elo() (float64, float64, bool) {
	n := float64(t.games())
	s := t.score()
	variance := (float64(t.wins)*sq(1-s) + float64(t.draws)*sq(halfPoint-s) + float64(t.losses)*sq(s)) / n
	margin := z95 * math.Sqrt(variance/n)
	low, high := s-margin, s+margin
	if low <= 0 || high >= 1 {
		return 0, 0, false
	}
	return eloOf(s), (eloOf(high) - eloOf(low)) / 2, true
}

func eloOf(s float64) float64 {
	return -eloScale * math.Log10(1/s-1)
}

func sq(x float64) float64 {
	return x * x
}

func nearestRank(values []int, fraction float64) int {
	sorted := slices.Sorted(slices.Values(values))
	rank := int(math.Ceil(fraction * float64(len(sorted))))
	return sorted[rank-1]
}
