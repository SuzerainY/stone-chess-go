package gamereview

import (
	"math"
	"testing"
)

func TestEloOfAnEvenScoreIsZeroWithItsMargin(t *testing.T) {
	tl := tally{wins: 10, losses: 10}
	elo, margin, ok := tl.elo()
	if !ok || math.Abs(elo) > 1e-9 || math.Round(margin) != 163 {
		t.Errorf("elo() = %v, %v, %t; want 0, 163, true", elo, margin, ok)
	}
}

func TestEloIsLeftOutWhenTheMarginReachesAPerfectScore(t *testing.T) {
	for _, tl := range []tally{{wins: 3}, {losses: 3}, {wins: 1, losses: 1}} {
		if _, _, ok := tl.elo(); ok {
			t.Errorf("elo() of %+v is defined", tl)
		}
	}
}

func TestNearestRankPercentiles(t *testing.T) {
	values := []int{9, 1, 8, 2, 3, 9}
	if got := nearestRank(values, medianFraction); got != 3 {
		t.Errorf("median = %d, want 3", got)
	}
	if got := nearestRank(values, tenthFraction); got != 1 {
		t.Errorf("p10 = %d, want 1", got)
	}
	if got := nearestRank([]int{7}, tenthFraction); got != 7 {
		t.Errorf("p10 of one value = %d, want 7", got)
	}
}

func TestEloMarginWeighsEachResultByItsDistanceFromTheScore(t *testing.T) {
	tl := tally{wins: 12, draws: 4, losses: 4}
	elo, margin, ok := tl.elo()
	if !ok || math.Round(elo) != 147 || math.Round(margin) != 161 {
		t.Errorf("elo() = %v, %v, %t; want 147, 161, true", elo, margin, ok)
	}
}
