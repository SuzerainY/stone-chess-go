package typecounts

import (
	"math"
	"testing"

	pt "github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

func countsWith(total, withA, withB, shared uint64, a, b pt.Tag) *Counts {
	c := &Counts{Positions: total}
	c.Types[a], c.Types[b], c.Pairs[a][b] = withA, withB, shared
	return c
}

func TestPhasePairsAreOneFamily(t *testing.T) {
	c := countsWith(1000, 500, 500, 500, pt.PhaseEndgame, pt.PhaseMiddlegame)
	if p := c.pair(pt.PhaseEndgame, pt.PhaseMiddlegame); !p.OneFamily {
		t.Error("phase-endgame and phase-middlegame not counted as one family")
	}
}

func TestOpenFamilyPairsAreNotOneFamily(t *testing.T) {
	if p := countsWith(10, 1, 1, 1, pt.Outpost, pt.ThinShield).pair(pt.Outpost, pt.ThinShield); p.OneFamily {
		t.Error("outpost and thin-shield counted as one family")
	}
}

func TestOverlapAndLift(t *testing.T) {
	p := countsWith(1000, 200, 400, 120, pt.Outpost, pt.ThinShield).pair(pt.Outpost, pt.ThinShield)
	if p.Overlap != 0.6 || p.Lift != 1.5 {
		t.Errorf("overlap %v, lift %v, want 0.6 and 1.5", p.Overlap, p.Lift)
	}
}

func TestAbsentTypeGivesNaNNotZero(t *testing.T) {
	p := countsWith(1000, 0, 400, 0, pt.Outpost, pt.ThinShield).pair(pt.Outpost, pt.ThinShield)
	if !math.IsNaN(p.Overlap) || !math.IsNaN(p.Lift) {
		t.Errorf("overlap %v, lift %v, want NaN for both", p.Overlap, p.Lift)
	}
}

func TestPairTableHoldsEveryPairOnceInOrder(t *testing.T) {
	var c Counts
	pairs := c.PairTable()
	if want := int(pt.NumTags) * int(pt.NumTags-1) / 2; len(pairs) != want {
		t.Fatalf("%d pairs, want %d", len(pairs), want)
	}
	for i := 1; i < len(pairs); i++ {
		prev, p := pairs[i-1], pairs[i]
		if p.A >= p.B || prev.A > p.A || (prev.A == p.A && prev.B >= p.B) {
			t.Fatalf("pair %d (%s, %s) out of order after (%s, %s)", i, p.A, p.B, prev.A, prev.B)
		}
	}
}
