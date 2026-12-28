package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

var testBookLines = []string{"e2e4 e7e5 g1f3 b8c6", "d2d4 d7d5 c2c4"}

func writeBookLines(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stone-openings.uci")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestABookRunNamesItsBookAndPlaysItsGamesFromItsLinesOrTheStandardStart(t *testing.T) {
	book := writeBookLines(t, testBookLines...)
	dir := filepath.Join(t.TempDir(), "games")
	if err := runGames(t, "-out", dir, "-book", book); err != nil {
		t.Fatal(err)
	}
	header, err := readHeader(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := selfplay.StartSet{SHA256: sha256Text([]byte(readText(t, book))), Count: len(testBookLines)}
	if header.Recipe.Book != want {
		t.Errorf("header names the book %+v, want %+v", header.Recipe.Book, want)
	}
	games, err := readChunk(dir, &header.Recipe, 0)
	if err != nil {
		t.Fatal(err)
	}
	fromBook := 0
	for i := range games {
		g := &games[i]
		if !beganAsTheBookRecipeSays(g, &header.Recipe) {
			t.Fatalf("game %d: %d unsearched plies, moves %v", g.Number, g.Prefix(), uciMoves(g))
		}
		_, _, ok := header.Recipe.BookStart(g.Number)
		fromBook += indicatorOf(ok)
	}
	if fromBook == 0 || fromBook == len(games) {
		t.Errorf("%d of %d games from the book", fromBook, len(games))
	}
}

func beganAsTheBookRecipeSays(g *selfplay.Game, r *selfplay.Recipe) bool {
	line, plies, ok := r.BookStart(g.Number)
	if !ok {
		return g.Prefix() == r.OrdinaryPlies(g.Number)
	}
	moves := strings.Fields(testBookLines[line])
	return g.Prefix() == len(moves)+plies && slices.Equal(uciMoves(g)[:len(moves)], moves)
}

func indicatorOf(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestABookRunNeedsLinesShorterThanThePlyCapAndNoStarts(t *testing.T) {
	long := writeBookLines(t, strings.Repeat("g1f3 g8f6 f3g1 f6g8 ", 6)+"g1f3 g8f6 f3g1")
	if err := runGames(t, "-out", filepath.Join(t.TempDir(), "games"), "-book", long); !errors.Is(err, errLongLine) {
		t.Errorf("a book line too long for the ply cap: %v, want %v", err, errLongLine)
	}
	book, starts := writeBookLines(t, testBookLines...), writeStarts(t, halfAChunk, testStartLines...)
	err := runGames(t, "-out", filepath.Join(t.TempDir(), "games"), "-book", book, "-starts", starts)
	if !errors.Is(err, selfplay.ErrBookStarts) {
		t.Errorf("a book and starts: %v, want %v", err, selfplay.ErrBookStarts)
	}
}
