package tagcorpus

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/training/positiontags"
)

var choosableFENs = []string{
	"3r2k1/5ppp/8/8/8/8/5PPP/3R2K1 w - - 0 1",
	"r1bqk2r/pppp1ppp/2n2n2/2b1p3/2B1P3/2NP1N2/PPP2PPP/R1BQK2R w KQkq - 0 5",
}

func choosablePositions(t *testing.T) []board.Position {
	t.Helper()
	var positions []board.Position
	for _, fen := range choosableFENs {
		p, err := board.ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		positions = append(positions, p)
	}
	return positions
}

func choose(t *testing.T, records int, tags positiontags.Set) *Chooser {
	t.Helper()
	positions := choosablePositions(t)
	var tagger positiontags.Tagger
	c := NewChooser(3, tags)
	for record := range uint64(records) {
		p := &positions[record%2]
		c.Add(record, tagger.Of(p), p)
	}
	return c
}

func TestAChooserDrawsMembersAndNonMembersOfTheTagsAskedFor(t *testing.T) {
	c := choose(t, 400, 1<<positiontags.RookEnding)
	members, others := c.Seen(positiontags.RookEnding)
	if members != 200 || others != 200 {
		t.Errorf("rook-ending saw %d members and %d non-members, want 200 and 200", members, others)
	}
	rook, opening := choosablePositions(t)[0], choosablePositions(t)[1]
	lines := c.Lines()
	want := append(slices.Repeat([]string{positiontags.CorpusLine(&rook)}, PerSide),
		slices.Repeat([]string{positiontags.CorpusLine(&opening)}, PerSide)...)
	if len(lines) != 3+2*PerSide || !slices.Equal(lines[3:], want) {
		t.Errorf("%d lines; after the real sample, want %d rook endings then %d openings", len(lines), PerSide, PerSide)
	}
	if m, o := c.Seen(positiontags.QueenEnding); m != 0 || o != 0 {
		t.Errorf("queen-ending, not asked for, saw %d and %d", m, o)
	}
}

func TestAChooserMarksATagWithFewerMembersThanItsDraw(t *testing.T) {
	c := choose(t, 2*PerSide-2, 1<<positiontags.RookEnding|1<<positiontags.QueenEnding)
	all := c.AllMembers()
	if !all[positiontags.RookEnding] || !all[positiontags.QueenEnding] || all[positiontags.Outpost] {
		t.Errorf("all members: rook-ending %v, queen-ending %v, outpost %v; want true, true, false",
			all[positiontags.RookEnding], all[positiontags.QueenEnding], all[positiontags.Outpost])
	}
	if c := choose(t, 2*PerSide, 1<<positiontags.RookEnding); c.AllMembers()[positiontags.RookEnding] {
		t.Error("rook-ending with exactly PerSide members is marked")
	}
}

func TestAddingATagLeavesAnotherTagsDrawAsItWas(t *testing.T) {
	one := choose(t, 400, 1<<positiontags.RookEnding)
	two := choose(t, 400, 1<<positiontags.RookEnding|1<<positiontags.PhaseMiddlegame)
	rook := positiontags.RookEnding
	if !slices.Equal(recordsOf(&one.members[rook]), recordsOf(&two.members[rook])) ||
		!slices.Equal(recordsOf(&one.real), recordsOf(&two.real)) {
		t.Error("asking for phase-middlegame too moved rook-ending's draw or the real sample")
	}
}

func recordsOf(b *bottom) []uint64 {
	var records []uint64
	for _, p := range b.picks {
		records = append(records, p.record)
	}
	slices.Sort(records)
	return records
}
