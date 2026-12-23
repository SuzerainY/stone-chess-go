package netdata

import (
	"slices"
	"testing"
)

const (
	shareGroups    = 1_000_000
	shareTolerance = 0.001
	pinnedGroups   = 2000
)

var pinnedHeldOut = []uint64{221, 414, 425, 586, 589, 610, 782, 1573, 1688, 1819}

func TestOneGroupInAHundredIsHeldOut(t *testing.T) {
	held := 0
	for g := range uint64(shareGroups) {
		held += int(SetOf(g))
	}
	if share := float64(held) / shareGroups; share < 1.0/HeldOutOneIn-shareTolerance ||
		share > 1.0/HeldOutOneIn+shareTolerance {
		t.Fatalf("%.4f of groups held out, want %.2f", share, 1.0/HeldOutOneIn)
	}
}

func TestTheHeldOutGroupsAreTheSameInEveryGeneration(t *testing.T) {
	var held []uint64
	for g := range uint64(pinnedGroups) {
		if SetOf(g) == Validation {
			held = append(held, g)
		}
	}
	if !slices.Equal(held, pinnedHeldOut) {
		t.Fatalf("held out %v below %d, want %v", held, pinnedGroups, pinnedHeldOut)
	}
}

func TestEverySetHasItsOwnName(t *testing.T) {
	if Train.String() == Validation.String() {
		t.Fatalf("both sets are named %q", Train)
	}
}
