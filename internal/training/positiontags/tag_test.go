package positiontags

import (
	"math/bits"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const checkedWalk = 20_000

var wingTags = []Tag{IsolatedQueenPawn, KingsUncastled, KingInCenter}

func familyRuleBroken(s Set) (family, bool) {
	for f := range numFamilies {
		n := bits.OnesCount64(uint64(s & familyMasks[f]))
		broken := (familyKinds[f] == exhaustive && n != 1) || (familyKinds[f] == exclusive && n > 1)
		if broken {
			return f, true
		}
	}
	return numFamilies, false
}

func TestEveryWalkPositionKeepsTheFamilyRules(t *testing.T) {
	for i, s := range walkSets() {
		if f, broken := familyRuleBroken(s); broken {
			t.Fatalf("walk position %d: family %d broken by %q", i, f, s)
		}
	}
}

func TestEveryExampleKeepsTheFamilyRules(t *testing.T) {
	var tagger Tagger
	for _, e := range allExamples(t) {
		p := mustParse(t, e.fen)
		if f, broken := familyRuleBroken(tagger.Of(&p)); broken {
			t.Errorf("%s: family %d broken", e.fen, f)
		}
	}
}

func tagsOfFEN(t *testing.T, tagger *Tagger, fen string) Set {
	t.Helper()
	p := mustParse(t, fen)
	return tagger.Of(&p)
}

func TestTheWalkIsTaggedTheSameAfterAColorFlipAndWithItsHiddenStateCleared(t *testing.T) {
	var tagger Tagger
	walk(checkedWalk, func(p *board.Position) {
		fen := p.FEN()
		want := tagger.Of(p)
		for _, other := range []string{colorFlipped(fen), hiddenStateCleared(fen)} {
			if got := tagsOfFEN(t, &tagger, other); got != want {
				t.Fatalf("%q: %q, but %q: %q", fen, want, other, got)
			}
		}
	})
}

func TestOnlyTheWingTagsChangeWhenTheBoardIsMirroredAcrossTheFiles(t *testing.T) {
	var tagger Tagger
	var wings Set
	for _, tag := range wingTags {
		wings |= 1 << tag
	}
	walk(checkedWalk, func(p *board.Position) {
		fen := p.FEN()
		want := tagger.Of(p) &^ wings
		if got := tagsOfFEN(t, &tagger, fileMirrored(fen)) &^ wings; got != want {
			t.Fatalf("%q: %q, but mirrored: %q", fen, want, got)
		}
	})
}

func TestEachWingTagHasAnExampleThatAMirrorAcrossTheFilesChanges(t *testing.T) {
	var tagger Tagger
	var changed Set
	for _, e := range allExamples(t) {
		tag, ok := TagNamed(e.tag)
		if ok && slices.Contains(wingTags, tag) {
			mirrored := tagsOfFEN(t, &tagger, fileMirrored(e.fen)).Has(tag)
			changed |= Set(indicator(mirrored != e.member)) << tag
		}
	}
	for _, tag := range wingTags {
		if !changed.Has(tag) {
			t.Errorf("%s: no example changes under a file mirror, so nothing shows it is tied to a wing", tag)
		}
	}
}

func TestSpecificDropsExactlyTheContextTags(t *testing.T) {
	for tag := range NumTags {
		context := contextFamilies[definitions[tag].family]
		if got := (Set(1) << tag).Specific() == 0; got != context {
			t.Errorf("%s: dropped by Specific = %v, want %v", tag, got, context)
		}
	}
}

func TestSetStringNamesItsTagsInBitOrder(t *testing.T) {
	s := Set(1)<<SafeChecks | Set(1)<<PhaseEndgame | Set(1)<<QueensOff
	if got, want := s.String(), "phase-endgame queens-off safe-checks"; got != want {
		t.Errorf("String = %q, want %q", got, want)
	}
}

func TestOfAllocatesNothing(t *testing.T) {
	var tagger Tagger
	p := mustParse(t, "r1bq1rk1/pp1nbppp/3p1n2/2pPp3/2P1P3/2N2N2/PP2BPPP/R1BQ1RK1 w - - 0 9")
	if allocs := testing.AllocsPerRun(100, func() { tagger.Of(&p) }); allocs != 0 {
		t.Errorf("Of allocates %v times a call, want 0", allocs)
	}
}

func BenchmarkOf(b *testing.B) {
	var positions []board.Position
	walk(checkedWalk, func(p *board.Position) { positions = append(positions, *p) })
	var tagger Tagger
	b.ResetTimer()
	for i := range b.N {
		tagger.Of(&positions[i%len(positions)])
	}
}

func TestExcludesHoldsForTwoTagsOfOneClosedFamilyOnly(t *testing.T) {
	cases := []struct {
		a, b Tag
		want bool
	}{
		{PhaseEndgame, PhaseMiddlegame, true},
		{Men2To5, Men8Plus, true},
		{QueenVsTwoRooks, Exchange, true},
		{RookEnding, MinorEnding, true},
		{PhaseEndgame, PhaseEndgame, false},
		{PhaseEndgame, Men2To5, false},
		{OpenCenter, Outpost, false},
		{QueensOff, RookEnding, false},
	}
	for _, c := range cases {
		if got := Excludes(c.a, c.b); got != c.want {
			t.Errorf("Excludes(%s, %s) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestNoWalkPositionHoldsTwoTagsThatExcludeEachOther(t *testing.T) {
	for _, s := range walkSets() {
		for a := range NumTags {
			for b := range NumTags {
				if s.Has(a) && s.Has(b) && Excludes(a, b) {
					t.Fatalf("%q holds %s and %s", s, a, b)
				}
			}
		}
	}
}

func TestTagNamedFindsEveryTagByItsNameAndNothingElse(t *testing.T) {
	for tag := range NumTags {
		if got, ok := TagNamed(tag.String()); !ok || got != tag {
			t.Errorf("TagNamed(%q) = %d %v", tag, got, ok)
		}
	}
	if _, ok := TagNamed("trapped-piece"); ok {
		t.Error("TagNamed found a later type")
	}
}
