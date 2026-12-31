package typecounts

import (
	"testing"

	pt "github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

var noSteps [pt.NumSteps]bool

func setOf(tags ...pt.Tag) pt.Set {
	var s pt.Set
	for _, t := range tags {
		s |= 1 << t
	}
	return s
}

func TestAddCountsEveryTypeAndEveryPairOnce(t *testing.T) {
	var c Counts
	c.Add(setOf(pt.PhaseMiddlegame, pt.Outpost, pt.ThinShield), &noSteps)
	c.Add(setOf(pt.PhaseMiddlegame, pt.Outpost), &noSteps)
	c.Add(setOf(pt.PhaseEndgame), &noSteps)
	c.Add(0, &noSteps)
	if c.Positions != 4 {
		t.Fatalf("positions = %d, want 4", c.Positions)
	}
	wantTypes := map[pt.Tag]uint64{pt.PhaseMiddlegame: 2, pt.Outpost: 2, pt.ThinShield: 1, pt.PhaseEndgame: 1}
	for tag := range pt.NumTags {
		if c.Types[tag] != wantTypes[tag] {
			t.Errorf("%s: %d positions, want %d", tag, c.Types[tag], wantTypes[tag])
		}
	}
	wantPairs := map[[2]pt.Tag]uint64{
		{pt.PhaseMiddlegame, pt.ThinShield}: 1,
		{pt.PhaseMiddlegame, pt.Outpost}:    2,
		{pt.ThinShield, pt.Outpost}:         1,
	}
	for a := range pt.NumTags {
		for b := range pt.NumTags {
			if c.Pairs[a][b] != wantPairs[[2]pt.Tag{a, b}] {
				t.Errorf("%s with %s: %d, want %d", a, b, c.Pairs[a][b], wantPairs[[2]pt.Tag{a, b}])
			}
		}
	}
}

func TestAddCountsEachStepThatHolds(t *testing.T) {
	var c Counts
	var held [pt.NumSteps]bool
	held[0], held[pt.NumSteps-1] = true, true
	c.Add(0, &held)
	held[0] = false
	c.Add(0, &held)
	for i, n := range c.Steps {
		want := uint64(0)
		switch i {
		case 0:
			want = 1
		case pt.NumSteps - 1:
			want = 2
		}
		if n != want {
			t.Errorf("step %d: %d positions, want %d", i, n, want)
		}
	}
}
