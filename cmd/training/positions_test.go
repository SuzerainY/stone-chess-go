package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/training/positions"
)

func playedGames(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	args := []string{"games", "-out", dir, "-games", "1000", "-nodes", "20", "-ply-cap", "200", "-workers", "4"}
	if err := run(args, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	return dir
}

func samplePositionsOf(games, out string) error {
	return run([]string{"positions", "-out", out, games}, io.Discard, io.Discard)
}

func readText(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestPositionsAreWrittenWithTheGamesHeaderAndTheirCounts(t *testing.T) {
	games := playedGames(t)
	out := filepath.Join(t.TempDir(), "positions")
	if err := samplePositionsOf(games, out); err != nil {
		t.Fatal(err)
	}
	summary := readText(t, filepath.Join(out, positionsSummaryName))
	if !strings.HasPrefix(summary, readText(t, filepath.Join(games, headerName))+"games 1000\n") {
		t.Fatalf("summary %q does not start with the games header and the count of games", summary)
	}
	for set := range positions.NumSets {
		lines := strings.Count(readText(t, filepath.Join(out, set.String()+positionsSuffix)), "\n")
		if count := fmt.Sprintf("\n%v %d\n", set, lines); lines == 0 || !strings.Contains(summary, count) {
			t.Errorf("%d %v lines, but the summary is %q", lines, set, summary)
		}
	}
	if partial, err := filepath.Glob(filepath.Join(out, "*"+partialSuffix)); err != nil || len(partial) != 0 {
		t.Errorf("left %v behind: %v", partial, err)
	}
}

func TestPositionsGoOnlyIntoANewDirectory(t *testing.T) {
	if err := samplePositionsOf(playedGames(t), t.TempDir()); err == nil {
		t.Error("positions were written into a directory that already existed")
	}
}

func TestPositionsNeedGames(t *testing.T) {
	games := playedGames(t)
	if err := os.Remove(chunkPath(games, 0)); err != nil {
		t.Fatal(err)
	}
	if err := samplePositionsOf(games, filepath.Join(t.TempDir(), "positions")); !errors.Is(err, errNoGames) {
		t.Errorf("positions from a run with no chunk: %v, want %v", err, errNoGames)
	}
}

func TestPositionsWantANewDirectoryAndAGamesDirectory(t *testing.T) {
	for _, args := range []string{"", "games", "-out new"} {
		err := run(append([]string{"positions"}, strings.Fields(args)...), io.Discard, io.Discard)
		if !errors.Is(err, errPositionsUsage) {
			t.Errorf("%q: %v, want %v", args, err, errPositionsUsage)
		}
	}
}

func TestPositionsOverASecondRunKeepTheFirstRunsAndAddItsOwn(t *testing.T) {
	first := playedGames(t)
	second := t.TempDir()
	starts := writeStarts(t, 500, testStartLines...)
	args := []string{
		"games", "-out", second, "-games", "1000", "-nodes", "20", "-ply-cap", "200", "-workers", "4",
		"-seed", "2", "-starts", starts,
	}
	if err := run(args, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	alone, both := filepath.Join(t.TempDir(), "alone"), filepath.Join(t.TempDir(), "both")
	if err := samplePositionsOf(first, alone); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"positions", "-out", both, first, second}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{positionsSummaryName, "train" + positionsSuffix, "held-out" + positionsSuffix} {
		before, after := readText(t, filepath.Join(alone, name)), readText(t, filepath.Join(both, name))
		if !strings.HasPrefix(after, before) || len(after) == len(before) {
			t.Errorf("%s over both runs does not extend the first run's", name)
		}
	}
	summary := readText(t, filepath.Join(both, positionsSummaryName))
	if !strings.Contains(summary, readText(t, filepath.Join(second, headerName))) {
		t.Errorf("summary %q lacks the second run's header", summary)
	}
}
