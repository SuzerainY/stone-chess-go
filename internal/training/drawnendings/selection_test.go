package drawnendings

import (
	"slices"
	"testing"
)

const (
	bishopsFEN = "8/8/4k3/8/8/8/1b6/4K2B w - - 0 1"
	sixMenFEN  = "8/8/4k3/8/3P4/1P6/1R6/4K2r w - - 0 1"
)

func repeated(p Position, n int) []Position {
	positions := make([]Position, n)
	for i := range positions {
		positions[i] = p
		positions[i].Game = uint64(i)
	}
	return positions
}

func takenOf(positions []Position) int {
	sel := newSelection()
	taken := 0
	for i := range positions {
		taken += indicator(sel.take(&positions[i]))
	}
	return taken
}

func TestTheSelectionKeepsOnlyDraws(t *testing.T) {
	for c := range NumCategories {
		p := endingAt(t, rookPawnFEN, 1, c, 0)
		if got := takenOf([]Position{p}); got != indicator(c == Draw) {
			t.Errorf("a %v was taken %d times", c, got)
		}
	}
}

func TestATypeKeepsAtMostItsCap(t *testing.T) {
	for _, c := range []struct {
		fen  string
		want int
	}{
		{rookPawnFEN, TypeCap},
		{rooksFEN, EqualPawnlessCap},
		{bishopsFEN, EqualPawnlessCap},
		{sevenMenFEN, TypeCap},
	} {
		if got := takenOf(repeated(endingAt(t, c.fen, 0, Draw, 0), 2*TypeCap)); got != c.want {
			t.Errorf("%s: kept %d, want %d", c.fen, got, c.want)
		}
	}
}

var typesBySection = [NumSections][]string{
	UpToFiveMen: {
		"4k3/8/8/8/8/8/P7/4K3 w - - 0 1", "4k3/8/8/8/8/8/PP6/4K3 w - - 0 1", "4k3/8/8/8/8/8/PPP5/4K3 w - - 0 1",
		"4k3/8/8/8/8/8/R7/4K3 w - - 0 1", "4k3/8/8/8/8/8/1Q6/4K3 w - - 0 1", "4k3/8/8/8/8/8/BN6/4K3 w - - 0 1",
		"4k3/p7/8/8/8/8/R7/4K3 w - - 0 1", "4k3/r7/8/8/8/8/1Q6/4K3 w - - 0 1", "4k3/b7/8/8/8/8/R7/4K3 w - - 0 1",
		"4k3/n7/8/8/8/8/R7/4K3 w - - 0 1",
	},
	SixOrSevenMen: {
		"4k3/p7/8/8/8/8/PP6/R3K3 w - - 0 1", "4k3/pp6/8/8/8/8/PP6/R3K3 w - - 0 1",
		"r3k3/p7/8/8/8/8/PP6/R3K3 w - - 0 1", "r3k3/8/8/8/8/8/PP6/R3K3 w - - 0 1",
		"4k3/8/8/8/8/8/PPPP4/4K3 w - - 0 1", "4k3/ppp5/8/8/8/8/PP6/4K3 w - - 0 1",
		"4k3/8/8/8/8/8/PPPPP3/4K3 w - - 0 1",
	},
}

func distinctTypes(t *testing.T, section Section, n int) []Position {
	t.Helper()
	fens := typesBySection[section]
	if n > len(fens) {
		t.Fatalf("%v has %d test types, want %d", section, len(fens), n)
	}
	seen := map[Signature]bool{}
	positions := make([]Position, n)
	for i, fen := range fens[:n] {
		positions[i] = endingAt(t, fen, 0, Draw, 0)
		s := positions[i].Signature
		if seen[s] || s.Section() != section || s.EqualPawnless() {
			t.Fatalf("%s is %v, not a new type of %v with pawns or unequal sides", fen, s, section)
		}
		seen[s] = true
	}
	return positions
}

func TestASectionKeepsAtMostItsCapAndTheOtherSectionIsUntouched(t *testing.T) {
	for s := range NumSections {
		positions := slices.Concat(distinctTypes(t, s, SectionCaps[s]/TypeCap+1),
			distinctTypes(t, 1-s, 1))
		var many []Position
		for _, p := range positions {
			many = append(many, repeated(p, TypeCap)...)
		}
		sel := newSelection()
		for i := range many {
			sel.take(&many[i])
		}
		if sel.kept[s] != SectionCaps[s] || sel.kept[1-s] != TypeCap {
			t.Errorf("%v: kept %v, want %d and %d", s, sel.kept, SectionCaps[s], TypeCap)
		}
	}
}

func TestASelectionIsFullOnlyWhenEverySectionIsFullAndShortWhileBelowItsMinimum(t *testing.T) {
	sel := newSelection()
	if sel.full() || !slices.Equal(sel.short(), []Section{UpToFiveMen, SixOrSevenMen}) {
		t.Fatalf("an empty selection: full %v, short %v", sel.full(), sel.short())
	}
	sel.kept = SectionMinimums
	if sel.full() || len(sel.short()) != 0 {
		t.Fatalf("at the minimums: full %v, short %v", sel.full(), sel.short())
	}
	sel.kept[UpToFiveMen] = SectionCaps[UpToFiveMen]
	if sel.full() {
		t.Fatal("full with one section below its cap")
	}
	sel.kept = SectionCaps
	if !sel.full() {
		t.Fatal("not full at every cap")
	}
}
