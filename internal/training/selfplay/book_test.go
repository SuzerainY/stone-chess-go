package selfplay

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	bookDraws     = 85_000
	bookTolerance = 0.01
)

func bookRecipe(lines int) Recipe {
	r := testRecipe()
	r.Book = StartSet{SHA256: strings.Repeat("1e", sha256Bytes), Count: lines}
	return r
}

func TestAboutFortyFiveOrdinaryGamesInEightyFiveStartFromTheBook(t *testing.T) {
	const lines = 7
	r := bookRecipe(lines)
	var fromBook int
	var usedLines [lines]int
	var usedPlies [MaxBookPlies + 1]int
	for n := range uint64(bookDraws) {
		line, plies, ok := r.BookStart(n)
		if !ok {
			continue
		}
		fromBook++
		usedLines[line]++
		usedPlies[plies]++
	}
	if share := float64(fromBook) / bookDraws; share < 45.0/85-bookTolerance || share > 45.0/85+bookTolerance {
		t.Fatalf("%.3f of games from the book, want %.3f", share, 45.0/85)
	}
	if slices.Contains(usedLines[:], 0) || slices.Contains(usedPlies[MinBookPlies:], 0) ||
		slices.ContainsFunc(usedPlies[:MinBookPlies], func(n int) bool { return n != 0 }) {
		t.Fatalf("lines drawn %v and random plies %v", usedLines, usedPlies)
	}
}

func TestARunWithoutABookHasNoBookGames(t *testing.T) {
	r := testRecipe()
	for n := range uint64(HalfBlock) {
		if _, _, ok := r.BookStart(n); ok {
			t.Fatalf("game %d is from a book the run lacks", n)
		}
	}
}

func bookGameNumbers(r *Recipe, count int) []uint64 {
	var numbers []uint64
	for n := uint64(0); len(numbers) < count; n++ {
		if _, _, ok := r.BookStart(n); ok {
			numbers = append(numbers, n)
		}
	}
	return numbers
}

func TestABookGameStartsWithItsLineThenItsRandomPlies(t *testing.T) {
	r := bookRecipe(2)
	lines := []Start{testMoves(t, "e2e4 e7e5 g1f3"), testMoves(t, "d2d4 d7d5")}
	pl := newPlayer(r.HashMB)
	for _, n := range bookGameNumbers(&r, testGames) {
		line, plies, _ := r.BookStart(n)
		g := pl.play(&r, lines, n)
		if g.Prefix() != len(lines[line])+plies || !slices.Equal(g.Moves[:len(lines[line])], lines[line]) {
			t.Errorf("game %d: %d unsearched plies, moves %v, want line %d and %d plies", n, g.Prefix(), g.Moves,
				line, plies)
		}
	}
}

func TestABookGameReadsBackWithItsStartUnscored(t *testing.T) {
	r := bookRecipe(1)
	lines := []Start{testMoves(t, "e2e4 e7e5 g1f3 b8c6 f1c4")}
	n := bookGameNumbers(&r, 1)[0]
	for _, g := range playGames(&r, lines, n, 1, 1) {
		got, err := parseGame(g.line(), &r)
		if err != nil || !reflect.DeepEqual(got, g) {
			t.Errorf("game %d read back as %+v, %v", g.Number, got, err)
		}
		short := scoredFrom(g.line(), MinBookPlies-1)
		if _, err := parseGame(short, &r); !errors.Is(err, errScore) {
			t.Errorf("game %d read back with too few unscored plies", g.Number)
		}
	}
}

func scoredFrom(line string, ply int) string {
	fields := strings.Fields(line)
	for i := headFields + ply; i < len(fields); i++ {
		if !strings.Contains(fields[i], labelSeparator) {
			fields[i] += labelSeparator + "0"
		}
	}
	return strings.Join(fields, " ")
}

func TestARecipeHasABookOrStartsNotBoth(t *testing.T) {
	r := bookRecipe(3)
	r.Starts = startsRecipe(3).Starts
	if err := r.Validate(); !errors.Is(err, ErrBookStarts) {
		t.Errorf("err = %v, want %v", err, ErrBookStarts)
	}
}

func TestABookIsNamedByALowercaseSHA256AndACount(t *testing.T) {
	for _, change := range []func(*Recipe){
		func(r *Recipe) { r.Book.SHA256 = "" },
		func(r *Recipe) { r.Book.SHA256 = strings.ToUpper(r.Book.SHA256) },
		func(r *Recipe) { r.Book.Count = 0 },
		func(r *Recipe) { r.Book.Count = -1 },
	} {
		r := bookRecipe(3)
		change(&r)
		if err := r.Validate(); !errors.Is(err, ErrBook) {
			t.Errorf("book %+v: %v, want %v", r.Book, err, ErrBook)
		}
	}
}

func TestAHeaderWithABookReadsBackAndKeepsItsLinesInOrder(t *testing.T) {
	r := bookRecipe(500)
	r.SoftNodes = 50
	h := Header{Recipe: r, Engine: "e", Bench: 1, Evaluation: "ab"}
	text := h.Format()
	if got, err := ParseHeader(text); err != nil || got != h {
		t.Fatalf("ParseHeader(%q) = %+v, %v", text, got, err)
	}
	soft, book, _ := strings.Cut(strings.SplitAfterN(text, "\n", 11)[10], "book")
	swapped := strings.Replace(text, soft+"book"+book, "book"+book+soft, 1)
	if _, err := ParseHeader(swapped); err == nil {
		t.Errorf("ParseHeader(%q) read the book before the soft node limit", swapped)
	}
}
