package gamereview

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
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
		reviews := reviewable(games)
		checkRowWidths(t, reviews, &scanLayout)
		for i := range reviews {
			reviews[i].oracle = make([]oracleEval, len(reviews[i].moves)+1)
		}
		checkRowWidths(t, reviews, &batchLayout)
	})
}

func FuzzMatchGame(f *testing.F) {
	text, err := os.ReadFile(matchGames)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(string(text))
	f.Add(matchGameText)
	f.Fuzz(func(t *testing.T, text string) {
		games, err := notation.ParseGames(text)
		if err != nil {
			return
		}
		checkTableWidths(t, matchTables(matchReviewable(t, games)))
	})
}

var matchErrors = []error{errMissingTag, errPlayers, errResult, errLateBook}

func matchReviewable(t *testing.T, games []notation.Game) []review {
	var reviews []review
	for i := range games {
		r, err := matchReview(&games[i], "1."+strconv.Itoa(i+1))
		switch {
		case err != nil && !slices.ContainsFunc(matchErrors, func(e error) bool { return errors.Is(err, e) }):
			t.Fatalf("matchReview error %v wraps no sentinel", err)
		case err == nil && r.bookPlies > len(r.moves):
			t.Fatalf("%d book plies in a game of %d", r.bookPlies, len(r.moves))
		case err == nil:
			r.oracle = make([]oracleEval, len(r.moves)+1)
			reviews = append(reviews, r)
		}
	}
	return reviews
}

func FuzzOracleMoves(f *testing.F) {
	f.Add("e2e4", "e2e4 e7e5 g1f3")
	f.Add("e7e8q", "e2e4 e2e4")
	f.Add("0000", "")
	f.Fuzz(func(t *testing.T, best, pv string) {
		result := uciclient.Result{BestMove: best, Lines: []uciclient.Line{{PV: strings.Fields(pv)}}}
		e, err := readResult(startFEN, &result)
		switch {
		case err != nil && !errors.Is(err, errOracleMove):
			t.Fatalf("readResult(%q, %q) = %v, wraps no sentinel", best, pv, err)
		case err == nil && (e.best != best || len(strings.Fields(e.pv)) > oraclePVPlies):
			t.Fatalf("readResult(%q, %q) = %+v", best, pv, e)
		}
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

func checkRowWidths(t *testing.T, reviews []review, l *layout) {
	checkTableWidths(t, tables(reviews, l))
}

func checkTableWidths(t *testing.T, tables []table) {
	for _, tb := range tables {
		for _, row := range tb.rows {
			if len(row) != len(tb.header) {
				t.Fatalf("%s row %q has %d cells, header %d", tb.name, row, len(row), len(tb.header))
			}
		}
	}
}
