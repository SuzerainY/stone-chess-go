package positiontypes

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

type steppedPositions struct {
	of   []Set
	held [][NumSteps]bool
}

var rareStepPositions = []string{
	"1nb1kb2/8/8/8/8/8/PP6/3QK3 w - - 0 1",
}

func stepAll(t *testing.T) steppedPositions {
	t.Helper()
	var tagger Tagger
	var all steppedPositions
	positions := provedPositions(t)
	for _, fen := range rareStepPositions {
		positions = append(positions, mustParse(t, fen))
	}
	for i := range positions {
		p := &positions[i]
		var held [NumSteps]bool
		s := tagger.Stepped(p, &held)
		if want := tagger.Of(p); s != want {
			t.Fatalf("%q: Stepped %q, then Of %q", p.FEN(), s, want)
		}
		all.of, all.held = append(all.of, s), append(all.held, held)
	}
	return all
}

func TestEachStepMovesOneEndOfOneClause(t *testing.T) {
	for i, s := range Steps() {
		r := s.relax
		if r.clauses == 0 || r.facts != 0 || r.extra != anyPosition || (r.lower == 0) == (r.raise == 0) {
			t.Errorf("step %d (%s, %s to %s): relaxation %+v moves not exactly one end", i, s.Tag, s.Clause, s.To, r)
		}
	}
}

func TestEveryMeasureHasABitInAClauseMask(t *testing.T) {
	if numMeasures > 64 {
		t.Fatalf("%d measures do not fit a 64-bit clause mask", numMeasures)
	}
}

func TestSteppedGivesOfsSetAndLeavesNothingRelaxed(t *testing.T) {
	stepAll(t)
}

func TestLooserStepsOnlyAddPositionsAndTighterOnlyRemove(t *testing.T) {
	all, steps := stepAll(t), Steps()
	for i := range steps {
		s := &steps[i]
		for j, of := range all.of {
			if published, stepped := of.Has(s.Tag), all.held[j][i]; published != stepped && s.Looser() == published {
				t.Fatalf("step %d (%s, %s to %s), looser %t: position %d published %t, stepped %t",
					i, s.Tag, s.Clause, s.To, s.Looser(), j, published, stepped)
			}
		}
	}
}

func TestEveryStepChangesTheAnswerOfSomePosition(t *testing.T) {
	all, steps := stepAll(t), Steps()
	for i := range steps {
		changed := 0
		for j, of := range all.of {
			changed += indicator(of.Has(steps[i].Tag) != all.held[j][i])
		}
		if changed == 0 {
			t.Errorf("step %d (%s, %s to %s) changes no answer", i, steps[i].Tag, steps[i].Clause, steps[i].To)
		}
	}
}

func TestStepsAtAFamilyEdgeMoveBothNeighbors(t *testing.T) {
	var tagger Tagger
	var held [NumSteps]bool
	fiveMen := mustParse(t, "4k3/ppp5/8/8/8/8/8/4K3 w - - 0 1")
	tagger.Stepped(&fiveMen, &held)
	steps := Steps()
	for i := range steps {
		if steps[i].To != "edge at 4 | 5" {
			continue
		}
		if want := steps[i].Tag == Men6To7; held[i] != want {
			t.Errorf("five men with the edge at 4 | 5: %s %t, want %t", steps[i].Tag, held[i], want)
		}
	}
}

func TestAnImbalanceStepMovesThePawnWindowOfTheSideWithThePattern(t *testing.T) {
	var tagger Tagger
	var held [NumSteps]bool
	twoPawnsDown := mustParse(t, "r3k2r/pp6/8/8/8/8/8/3QK3 w - - 0 1")
	if tagger.Stepped(&twoPawnsDown, &held).Has(QueenVsTwoRooks) {
		t.Fatal("a queen two pawns down against two rooks is tagged at the published window")
	}
	steps := Steps()
	for i := range steps {
		if steps[i].Tag != QueenVsTwoRooks {
			continue
		}
		if want := steps[i].To == "-2"; held[i] != want {
			t.Errorf("queen two pawns down, window moved to %s: %t, want %t", steps[i].To, held[i], want)
		}
	}
}

func BenchmarkStepped(b *testing.B) {
	var positions []board.Position
	walk(checkedWalk, func(p *board.Position) { positions = append(positions, *p) })
	var tagger Tagger
	var held [NumSteps]bool
	b.ResetTimer()
	for i := range b.N {
		tagger.Stepped(&positions[i%len(positions)], &held)
	}
}

func TestSteppedAllocatesNothing(t *testing.T) {
	p := mustParse(t, sampleFEN)
	var tagger Tagger
	var held [NumSteps]bool
	if allocs := testing.AllocsPerRun(100, func() { tagger.Stepped(&p, &held) }); allocs != 0 {
		t.Errorf("Stepped allocates %.1f times a position", allocs)
	}
}
