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
	for _, tl := range []tally{{wins: 30}, {losses: 30}, {wins: 10, losses: 1}} {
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

func TestEloNeedsTenGames(t *testing.T) {
	if _, _, ok := (&tally{wins: 5, draws: 1, losses: 3}).elo(); ok {
		t.Error("elo() of 9 games is defined")
	}
	if _, _, ok := (&tally{wins: 5, draws: 2, losses: 3}).elo(); !ok {
		t.Error("elo() of 10 games is undefined")
	}
}

func TestWholeNeverPrintsMinusZero(t *testing.T) {
	cases := map[float64]string{-0.4: "0", math.Copysign(0, -1): "0", -0.6: "-1", 162.5: "163"}
	for x, want := range cases {
		if got := whole(x); got != want {
			t.Errorf("whole(%v) = %q, want %q", x, got, want)
		}
	}
}

func TestMeanRatingSkipsUnratedOpponents(t *testing.T) {
	var tl tally
	for _, text := range []string{"1500", "?", "1700", ""} {
		tl.addRating(text)
	}
	if mean, ok := tl.meanRating(); !ok || mean != 1600 {
		t.Errorf("meanRating = %v, %t; want 1600, true", mean, ok)
	}
	if _, ok := (&tally{}).meanRating(); ok {
		t.Error("meanRating of no ratings is defined")
	}
}

func TestScoreRowsShowEloFromTenGames(t *testing.T) {
	cases := []struct {
		tl   tally
		want int
	}{
		{tally{}, 0},
		{tally{wins: 5, draws: 1, losses: 3}, 5},
		{tally{wins: 5, draws: 2, losses: 3}, 7},
	}
	for _, c := range cases {
		var s table
		scoreRows(&s, allGroup, &c.tl)
		if len(s.rows) != c.want {
			t.Errorf("%+v: %d rows, want %d", c.tl, len(s.rows), c.want)
		}
	}
}
