package positiontags

import (
	"slices"
	"testing"
)

func TestEveryExampleIsTaggedAsStatedAndSoAreItsFlipAndItsClearedBoard(t *testing.T) {
	var tagger Tagger
	for _, e := range allExamples(t) {
		tag, ok := tagNamed(e.tag)
		if !ok {
			continue
		}
		for _, fen := range []string{e.fen, colourFlipped(e.fen), hiddenStateCleared(e.fen)} {
			p := mustParse(t, fen)
			if p.InCheck() {
				t.Errorf("%s: the side to move is in check", fen)
			}
			if got := tagger.Of(&p).Has(tag); got != e.member {
				t.Errorf("%s on %q = %v, want %v", e.tag, fen, got, e.member)
			}
		}
	}
}

func TestTheExamplesNameOnlyTagsOfTheTableAndTheLaterOnes(t *testing.T) {
	for _, e := range allExamples(t) {
		if _, ok := tagNamed(e.tag); !ok && !slices.Contains(laterTags, e.tag) {
			t.Errorf("%q names no tag", e.tag)
		}
	}
}

func TestEveryTagHasAMemberAndANearMiss(t *testing.T) {
	var members, misses [NumTags]int
	for _, e := range allExamples(t) {
		tag, ok := tagNamed(e.tag)
		if !ok {
			continue
		}
		members[tag] += indicator(e.member)
		misses[tag] += indicator(!e.member)
	}
	for tag := range NumTags {
		if members[tag] == 0 || misses[tag] == 0 {
			t.Errorf("%s: %d members and %d near misses, want at least one of each", tag, members[tag], misses[tag])
		}
	}
}

func TestTagNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for tag := range NumTags {
		if seen[tag.String()] || tag.String() == "" {
			t.Errorf("tag %d: name %q is empty or used twice", tag, tag)
		}
		seen[tag.String()] = true
	}
}

func TestTheLaterTagsAreNotInTheTableYet(t *testing.T) {
	for _, name := range laterTags {
		if _, ok := tagNamed(name); ok {
			t.Errorf("%s is in the table: remove it from laterTags", name)
		}
	}
}
