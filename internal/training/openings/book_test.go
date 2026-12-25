package openings

import (
	"errors"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	testMargin  = 50
	testLines   = 4
	testWorkers = 2

	testFinalNodes     = 5_000
	testCandidateNodes = 2_000
)

var (
	errStopped = errors.New("stopped")
	testRecipe = Recipe{
		Seed: testSeed, Margin: testMargin, FirstPlyNodes: testFirstPlyNodes, FirstPlyWindow: testWindow,
		FinalNodes: testFinalNodes,
	}
)

func keepQuiet(Tally) error {
	return nil
}

func makeLines(t *testing.T, r Recipe, lines, workers int) []Line {
	t.Helper()
	made, err := Make(r, lines, workers, keepQuiet)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

func TestTheNumberOfWorkersDoesNotChangeTheBook(t *testing.T) {
	one, three := makeLines(t, testRecipe, testLines, 1), makeLines(t, testRecipe, testLines, 3)
	if !slices.Equal(one, three) {
		t.Fatalf("one worker made %q, three made %q", one, three)
	}
}

func TestAShorterBookIsTheStartOfALongerOne(t *testing.T) {
	const shorter = testLines / 2
	short, long := makeLines(t, testRecipe, shorter, testWorkers), makeLines(t, testRecipe, testLines, testWorkers)
	if len(short) != shorter || len(long) != testLines || !slices.Equal(short, long[:shorter]) {
		t.Fatalf("%d lines are %q, and %d are %q", shorter, short, testLines, long)
	}
}

func TestAnotherSeedGivesAnotherBook(t *testing.T) {
	other := testRecipe
	other.Seed++
	if first, second := makeLines(t, testRecipe, 1, 1), makeLines(t, other, 1, 1); slices.Equal(first, second) {
		t.Fatalf("seeds %d and %d both gave %q", testRecipe.Seed, other.Seed, first)
	}
}

func TestEveryLineIsAcceptedAndHasOneOfTheLengths(t *testing.T) {
	a := newAnalyst(draftHashMB)
	for _, l := range makeLines(t, testRecipe, testLines, testWorkers) {
		moves, err := parseLine(l.UCI)
		if err != nil {
			t.Fatal(err)
		}
		p := finalPosition(moves)
		verdict, score := a.judge(&p, testFinalNodes)
		if verdict != Accepted || !slices.Contains(lineLengths, len(moves)) {
			t.Errorf("%q, %d plies, is judged %q at %d", l.UCI, len(moves), verdict, score)
		}
	}
}

func TestEveryLineOpensWithWeightedMoves(t *testing.T) {
	plies := scoreFirstPlies(testRecipe, testWorkers)
	for _, l := range makeLines(t, testRecipe, testLines, testWorkers) {
		moves, err := parseLine(l.UCI)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(plies.first.moves, moves[0]) || !slices.Contains(plies.replies[moves[0]].moves, moves[1]) {
			t.Errorf("%q opens with a move that has no weight", l.UCI)
		}
	}
}

func TestEveryLineEndsWithWhiteToMove(t *testing.T) {
	for _, length := range lineLengths {
		if length%chess.NumColors != 0 {
			t.Errorf("a line of %d plies ends with Black to move", length)
		}
	}
}

func TestOnlyTheFirstLineToAPositionIsAdded(t *testing.T) {
	b := book{ends: map[string]bool{}}
	first, second := Line{UCI: "g1f3 e7e5", EPD: "same"}, Line{UCI: "e2e4 e7e5", EPD: "same"}
	drafts := []draft{
		{line: Line{EPD: "same"}, verdict: InCheck},
		{line: first, verdict: Accepted},
		{line: second, verdict: Accepted},
	}
	for i := range drafts {
		b.add(&drafts[i])
	}
	if want := (Tally{Accepted: 1, InCheck: 1, Repeated: 1}); b.tally != want || !slices.Equal(b.lines, []Line{first}) {
		t.Fatalf("the book holds %q with tally %v, want only %q with %v", b.lines, b.tally, first, want)
	}
}

func TestProgressEndsWithTheWholeBook(t *testing.T) {
	var last Tally
	if _, err := Make(testRecipe, testLines, testWorkers, func(tally Tally) error {
		last = tally
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if last[Accepted] != testLines {
		t.Fatalf("the last progress report has %d lines, want %d", last[Accepted], testLines)
	}
}

func TestMakeStopsWhenProgressCannotBeReported(t *testing.T) {
	_, err := Make(testRecipe, 1, 1, func(Tally) error { return errStopped })
	if !errors.Is(err, errStopped) {
		t.Fatalf("Make = %v, want %v", err, errStopped)
	}
}
