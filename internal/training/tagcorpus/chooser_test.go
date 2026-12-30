package tagcorpus

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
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

func choose(t *testing.T, records int, tags positiontypes.Set) *Chooser {
	t.Helper()
	positions := choosablePositions(t)
	var tagger positiontypes.Tagger
	c := NewChooser(3, tags, nil)
	for record := range uint64(records) {
		p := &positions[record%2]
		c.Add(record, tagger.Of(p), p)
	}
	return c
}

func TestAChooserDrawsMembersAndNonMembersOfTheTagsAskedFor(t *testing.T) {
	c := choose(t, 400, 1<<positiontypes.RookEnding)
	members, others := c.Seen(positiontypes.RookEnding)
	if members != 200 || others != 200 {
		t.Errorf("rook-ending saw %d members and %d non-members, want 200 and 200", members, others)
	}
	rook, opening := choosablePositions(t)[0], choosablePositions(t)[1]
	lines := c.Lines()
	want := append(slices.Repeat([]string{positiontypes.CorpusLine(&rook)}, PerSide),
		slices.Repeat([]string{positiontypes.CorpusLine(&opening)}, PerSide)...)
	if len(lines) != 3+2*PerSide || !slices.Equal(lines[3:], want) {
		t.Errorf("%d lines; after the real sample, want %d rook endings then %d openings", len(lines), PerSide, PerSide)
	}
	if m, o := c.Seen(positiontypes.QueenEnding); m != 0 || o != 0 {
		t.Errorf("queen-ending, not asked for, saw %d and %d", m, o)
	}
}

func TestAChooserMarksATagWithFewerMembersThanItsDraw(t *testing.T) {
	c := choose(t, 2*PerSide-2, 1<<positiontypes.RookEnding|1<<positiontypes.QueenEnding)
	all := c.AllMembers()
	if !all[positiontypes.RookEnding] || !all[positiontypes.QueenEnding] || all[positiontypes.Outpost] {
		t.Errorf("all members: rook-ending %v, queen-ending %v, outpost %v; want true, true, false",
			all[positiontypes.RookEnding], all[positiontypes.QueenEnding], all[positiontypes.Outpost])
	}
	if c := choose(t, 2*PerSide, 1<<positiontypes.RookEnding); c.AllMembers()[positiontypes.RookEnding] {
		t.Error("rook-ending with exactly PerSide members is marked")
	}
}

func TestAddingATagLeavesAnotherTagsDrawAsItWas(t *testing.T) {
	one := choose(t, 400, 1<<positiontypes.RookEnding)
	two := choose(t, 400, 1<<positiontypes.RookEnding|1<<positiontypes.PhaseMiddlegame)
	rook := positiontypes.RookEnding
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

func markedTags(marks ...positiontypes.Tag) []positiontypes.ReleasedTag {
	tags := make([]positiontypes.ReleasedTag, positiontypes.NumTags)
	for t := range positiontypes.NumTags {
		tags[t] = positiontypes.ReleasedTag{Bit: int(t), Name: t.String()}
	}
	for _, t := range marks {
		tags[t].AllMembers = true
	}
	return tags
}

func TestATagNotDrawnKeepsItsMarkAndADrawnTagTakesItsNewOne(t *testing.T) {
	few := choose(t, 2*PerSide-2, 1<<positiontypes.RookEnding)
	got := few.marks(markedTags(positiontypes.Outpost))
	if !got[positiontypes.Outpost] || !got[positiontypes.RookEnding] || got[positiontypes.QueenEnding] {
		t.Errorf("outpost carried %v, rook-ending drawn short %v, queen-ending never marked %v",
			got[positiontypes.Outpost], got[positiontypes.RookEnding], got[positiontypes.QueenEnding])
	}
	many := choose(t, 400, 1<<positiontypes.RookEnding)
	if many.marks(markedTags(positiontypes.RookEnding))[positiontypes.RookEnding] {
		t.Error("rook-ending, drawn again with enough members, kept its old mark")
	}
}

func TestReleaseAppendsTheDrawsToTheCorpusAndDescribesTheWhole(t *testing.T) {
	positions := choosablePositions(t)
	before := []string{positiontypes.CorpusLine(&positions[1])}
	var tagger positiontypes.Tagger
	c := NewChooser(3, 1<<positiontypes.RookEnding, before)
	for record := range uint64(2*PerSide - 2) {
		c.Add(record, tagger.Of(&positions[record%2]), &positions[record%2])
	}
	corpus, release, err := c.Release("1.1.0", "source", markedTags(positiontypes.Outpost))
	if err != nil {
		t.Fatal(err)
	}
	if want := slices.Concat(before, c.Lines()); !slices.Equal(corpus, want) {
		t.Fatalf("the corpus is %d lines, want the %d before then the %d drawn", len(corpus), len(before),
			len(c.Lines()))
	}
	summary, err := positiontypes.Summarise(corpus)
	if err != nil {
		t.Fatal(err)
	}
	marks := c.marks(markedTags(positiontypes.Outpost))
	want := positiontypes.NewRelease("1.1.0", "source", corpus, &summary, &marks)
	if release.Format() != want.Format() {
		t.Errorf("the entry\n%s\nis not the corpus's\n%s", release.Format(), want.Format())
	}
}

func TestAChooserNeverDrawsALineTheEarlierCorpusHolds(t *testing.T) {
	positions := choosablePositions(t)
	rook, opening := positiontypes.CorpusLine(&positions[0]), positiontypes.CorpusLine(&positions[1])
	var tagger positiontypes.Tagger
	c := NewChooser(3, 1<<positiontypes.RookEnding, []string{rook})
	for record := range uint64(400) {
		c.Add(record, tagger.Of(&positions[record%2]), &positions[record%2])
	}
	want := slices.Repeat([]string{opening}, 3+PerSide)
	if got := c.Lines(); !slices.Equal(got, want) {
		t.Errorf("drew %d lines, want only the %d openings: the corpus already holds the rook ending", len(got),
			len(want))
	}
	if members, others := c.Seen(positiontypes.RookEnding); members != 200 || others != 200 {
		t.Errorf("rook-ending saw %d members and %d non-members, want 200 and 200", members, others)
	}
}
