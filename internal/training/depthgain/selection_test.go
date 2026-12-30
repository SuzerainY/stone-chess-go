package depthgain

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

const (
	selectionPositions = 1000
	selectionMargin    = 0.01
)

type ranked struct {
	tag    positiontypes.Tag
	beyond float64
	rank   int
	status Status
}

func selectionHalf() *halfTally {
	return &halfTally{specific: map[positiontypes.Set]int{
		setOf([]positiontypes.Tag{positiontypes.Outpost}):                           50,
		setOf([]positiontypes.Tag{positiontypes.Outpost, positiontypes.ThinShield}): 50,
		setOf([]positiontypes.Tag{positiontypes.ThinShield}):                        50,
		setOf([]positiontypes.Tag{positiontypes.OpenCenter}):                        90,
		setOf([]positiontypes.Tag{positiontypes.SafeChecks}):                        20,
		setOf([]positiontypes.Tag{positiontypes.FewMoves}):                          5,
		setOf([]positiontypes.Tag{positiontypes.KingInCenter}):                      100,
		setOf([]positiontypes.Tag{positiontypes.AdvancedPasser}):                    4,
		setOf(nil): 631,
	}}
}

func TestTheSelectionTakesTypesFromTheTopUntilTheNextWouldPassAQuarter(t *testing.T) {
	cases := []ranked{
		{positiontypes.ThinShield, 0.04, 2, Chosen},
		{positiontypes.Outpost, 0.05, 1, Chosen},
		{positiontypes.OpenCenter, 0.03, 3, Chosen},
		{positiontypes.SafeChecks, 0.02, 4, BeyondCoverage},
		{positiontypes.FewMoves, 0.015, 5, BeyondCoverage},
		{positiontypes.KingInCenter, selectionMargin, 6, NotAboveMargin},
		{positiontypes.AdvancedPasser, 0.9, 0, TooRare},
	}
	rankings := make([]Ranking, len(cases))
	for i, c := range cases {
		n := covered(selectionHalf(), setOf([]positiontypes.Tag{c.tag}))
		rankings[i] = newRanking(c.tag, estimate{n: n, beyond: c.beyond, share: 0.1}, selectionPositions)
	}
	chosen := choose(rankings, selectionHalf(), selectionPositions, selectionMargin)
	want := []positiontypes.Tag{positiontypes.Outpost, positiontypes.ThinShield, positiontypes.OpenCenter}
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
		r := newRanking(positiontypes.Outpost, estimate{n: c.n, share: c.share}, selectionPositions)
		if r.eligible != c.eligible || (!c.eligible && r.Status != c.status) {
			t.Errorf("%v positions holding %v of their cells: eligible %v, %v", c.n, c.share, r.eligible, r.Status)
		}
	}
}

func TestNoEligibleTypeAboveTheMarginChoosesNothing(t *testing.T) {
	rankings := []Ranking{newRanking(positiontypes.Outpost, estimate{n: 100, beyond: -0.2, share: 0.1}, 1000)}
	if chosen := choose(rankings, selectionHalf(), selectionPositions, selectionMargin); len(chosen) != 0 {
		t.Fatalf("chosen %v, want none", chosen)
	}
}
