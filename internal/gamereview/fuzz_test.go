package gamereview

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/notation"
)

func FuzzCommentCommands(f *testing.F) {
	for _, seed := range []string{
		"[%clk 0:03:00]", "[%clk 1:02:03.5] [%eval 0.25,7]", "[%eval #-3,12]", "[%eval 99.99,1]", "[%clk", "[%eval ,]",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, comment string) {
		checkClockCommand(t, comment)
		checkEvalCommand(t, comment)
	})
}

func checkClockCommand(t *testing.T, comment string) {
	clock, err := clockAfter([]string{comment})
	switch {
	case err != nil && !errors.Is(err, errNoClock) && !errors.Is(err, errClock):
		t.Fatalf("clock error %v from %q wraps no sentinel", err, comment)
	case err == nil && clock < 0:
		t.Fatalf("clock %v from %q", clock, comment)
	}
}

func checkEvalCommand(t *testing.T, comment string) {
	text, ok := command([]string{comment}, evalCommand)
	if !ok {
		return
	}
	e, err := parseEval(text)
	switch {
	case err != nil && !errors.Is(err, errEval):
		t.Fatalf("eval error %v from %q wraps no sentinel", err, comment)
	case err == nil && (e.score.cp < -scoreClamp || e.score.cp > scoreClamp || e.depth < 0):
		t.Fatalf("eval %+v from %q is out of range", e, comment)
	}
}

func FuzzReviewGame(f *testing.F) {
	files, err := filepath.Glob(filepath.Join(gamesDir, "*.pgn"))
	if err != nil {
		f.Fatal(err)
	}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(text))
	}
	f.Fuzz(func(t *testing.T, text string) {
		games, err := notation.ParseGames(text)
		if err != nil {
			return
		}
		checkRowWidths(t, reviewable(games))
	})
}

func reviewable(games []notation.Game) []review {
	var reviews []review
	for i := range games {
		if r, err := reviewGame(&games[i]); err == nil {
			reviews = append(reviews, r)
		}
	}
	return reviews
}

func checkRowWidths(t *testing.T, reviews []review) {
	for _, tb := range scanTables(reviews) {
		for _, row := range tb.rows {
			if len(row) != len(tb.header) {
				t.Fatalf("%s row %q has %d cells, header %d", tb.name, row, len(row), len(tb.header))
			}
		}
	}
}
