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

func TestPrintedCutOffIsDecidedOnTheCounts(t *testing.T) {
	cases := []struct {
		name                 string
		withA, withB, shared uint64
		printed              bool
	}{
		{"exactly one half with exactly the minimum shared", 200, 400, 100, true},
		{"one half with one fewer than the minimum shared", 198, 400, 99, false},
		{"just under one half", 201, 400, 100, false},
		{"rarer type second", 400, 200, 100, true},
		{"every position of the rarer type", 150, 150, 150, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := countsWith(1000, tc.withA, tc.withB, tc.shared, pt.Outpost, pt.ThinShield)
			if p := c.pair(pt.Outpost, pt.ThinShield); p.Printed != tc.printed {
				t.Errorf("printed = %t, want %t (overlap %.4f)", p.Printed, tc.printed, p.Overlap)
			}
		})
	}
}

func TestOneFamilyPairsAreNeverPrinted(t *testing.T) {
	c := countsWith(1000, 500, 500, 500, pt.PhaseEndgame, pt.PhaseMiddlegame)
	p := c.pair(pt.PhaseEndgame, pt.PhaseMiddlegame)
	if !p.OneFamily || p.Printed {
		t.Errorf("one family = %t, printed = %t, want true and false", p.OneFamily, p.Printed)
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
	if !math.IsNaN(p.Overlap) || !math.IsNaN(p.Lift) || p.Printed {
		t.Errorf("overlap %v, lift %v, printed %t, want NaN, NaN and false", p.Overlap, p.Lift, p.Printed)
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

func TestPrintedKeepsOnlyPrintedPairsByOverlapDescending(t *testing.T) {
	pairs := []Pair{
		{A: pt.Outpost, B: pt.ThinShield, Overlap: 0.6, Printed: true},
		{A: pt.Outpost, B: pt.SafeChecks, Overlap: 0.9, Printed: false},
		{A: pt.ThinShield, B: pt.SafeChecks, Overlap: 0.8, Printed: true},
		{A: pt.KingInCenter, B: pt.SafeChecks, Overlap: 0.6, Printed: true},
	}
	got := Printed(pairs)
	want := []pt.Tag{pt.ThinShield, pt.Outpost, pt.KingInCenter}
	if len(got) != len(want) {
		t.Fatalf("%d printed pairs, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].A != want[i] {
			t.Errorf("printed %d is (%s, %s), want %s first", i, got[i].A, got[i].B, want[i])
		}
	}
	if pairs[0].B != pt.ThinShield || pairs[1].B != pt.SafeChecks || pairs[2].A != pt.ThinShield {
		t.Error("Printed changed the table it was given")
	}
}
