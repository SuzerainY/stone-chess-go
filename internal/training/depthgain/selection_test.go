package depthgain

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
)

const (
	selectionPositions = 1000
	selectionMargin    = 0.01
)

type ranked struct {
	tag    positiontags.Tag
	beyond float64
	rank   int
	status Status
}

func selectionHalf() *halfTally {
	return &halfTally{specific: map[positiontags.Set]int{
		setOf([]positiontags.Tag{positiontags.Outpost}):                          50,
		setOf([]positiontags.Tag{positiontags.Outpost, positiontags.ThinShield}): 50,
		setOf([]positiontags.Tag{positiontags.ThinShield}):                       50,
		setOf([]positiontags.Tag{positiontags.OpenCenter}):                       90,
		setOf([]positiontags.Tag{positiontags.SafeChecks}):                       20,
		setOf([]positiontags.Tag{positiontags.FewMoves}):                         5,
		setOf([]positiontags.Tag{positiontags.KingInCenter}):                     100,
		setOf([]positiontags.Tag{positiontags.AdvancedPasser}):                   4,
		setOf(nil): 631,
	}}
}

func TestTheSelectionTakesTypesFromTheTopUntilTheNextWouldPassAQuarter(t *testing.T) {
	cases := []ranked{
		{positiontags.ThinShield, 0.04, 2, Chosen},
		{positiontags.Outpost, 0.05, 1, Chosen},
		{positiontags.OpenCenter, 0.03, 3, Chosen},
		{positiontags.SafeChecks, 0.02, 4, BeyondCoverage},
		{positiontags.FewMoves, 0.015, 5, BeyondCoverage},
		{positiontags.KingInCenter, selectionMargin, 6, NotAboveMargin},
		{positiontags.AdvancedPasser, 0.9, 0, TooRare},
	}
	rankings := make([]Ranking, len(cases))
	for i, c := range cases {
		n := covered(selectionHalf(), setOf([]positiontags.Tag{c.tag}))
		rankings[i] = newRanking(c.tag, estimate{n: n, beyond: c.beyond, share: 0.1}, selectionPositions)
	}
	chosen := choose(rankings, selectionHalf(), selectionPositions, selectionMargin)
	want := []positiontags.Tag{positiontags.Outpost, positiontags.ThinShield, positiontags.OpenCenter}
	if !slices.Equal(chosen, want) {
		t.Fatalf("chosen %v, want %v: a position counts once, and the set stops at the first that passes 25%%",
			chosen, want)
	}
	for i, c := range cases {
		if r := rankings[i]; r.Rank != c.rank || r.Status != c.status {
			t.Errorf("%v: rank %d, %v; want rank %d, %v", c.tag, r.Rank, r.Status, c.rank, c.status)
		}
	}
}

func TestATypeIsEligibleFromHalfAPercentOfPositionsAndUpToHalfOfItsCells(t *testing.T) {
	cases := []struct {
		n, share float64
		status   Status
		eligible bool
	}{
		{5, 0.5, NotAboveMargin, true},
		{4, 0.1, TooRare, false},
		{500, 0.51, NotSeparable, false},
	}
	for _, c := range cases {
		r := newRanking(positiontags.Outpost, estimate{n: c.n, share: c.share}, selectionPositions)
		if r.eligible != c.eligible || (!c.eligible && r.Status != c.status) {
			t.Errorf("%v positions holding %v of their cells: eligible %v, %v", c.n, c.share, r.eligible, r.Status)
		}
	}
}

func TestNoEligibleTypeAboveTheMarginChoosesNothing(t *testing.T) {
	rankings := []Ranking{newRanking(positiontags.Outpost, estimate{n: 100, beyond: -0.2, share: 0.1}, 1000)}
	if chosen := choose(rankings, selectionHalf(), selectionPositions, selectionMargin); len(chosen) != 0 {
		t.Fatalf("chosen %v, want none", chosen)
	}
}
