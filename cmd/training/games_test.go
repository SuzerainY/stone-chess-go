package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

func TestGamesDefaultsAreTheTunersRecipe(t *testing.T) {
	got, err := parseGamesRequest([]string{"-out", "dir"}, io.Discard)
	want := gamesRequest{
		dir: "dir", games: 200_000, workers: runtime.NumCPU(),
		recipe: selfplay.Recipe{
			Seed: 1, Nodes: 20_000, StartNodes: 5_000, StartMaxScore: 300,
			RandomPlies: selfplay.PlyRange{Min: 8, Max: 8}, PlyCap: 1_000, HashMB: 16,
		},
	}
	if err != nil || got != want {
		t.Fatalf("parseGamesRequest = %+v, %v, want %+v", got, err, want)
	}
}

func TestARunsHeaderNamesTheBenchCountItIsGiven(t *testing.T) {
	nodes := benchNodes(func() (uint64, error) { return 1234567, nil })
	r := selfplay.Recipe{Seed: 7}
	h, err := nodes.runHeader(&r)
	if err != nil || h.Bench != 1234567 || h.Recipe != r {
		t.Fatalf("runHeader = %+v, %v; want bench 1234567 and the recipe", h, err)
	}
}

func TestARunRefusesToStartWhenTheBenchFails(t *testing.T) {
	failed := errors.New("no bench")
	nodes := benchNodes(func() (uint64, error) { return 0, failed })
	if err := runWith(nodes, []string{"games", "-out", t.TempDir()}, io.Discard, io.Discard); !errors.Is(err, failed) {
		t.Fatalf("games gives %v, want %v", err, failed)
	}
}

func TestSoftNodesSetsTheRecipesSoftNodeLimit(t *testing.T) {
	got, err := parseGamesRequest(strings.Fields("-out dir -nodes 20000 -soft-nodes 5000"), io.Discard)
	if err != nil || got.recipe.SoftNodes != 5000 || got.recipe.Nodes != 20000 {
		t.Fatalf("parseGamesRequest = %+v, %v, want a soft limit of 5000 under a hard one of 20000", got, err)
	}
}

func TestRandomPliesSetsTheRangeOfAStandardStart(t *testing.T) {
	got, err := parseGamesRequest(strings.Fields("-out dir -random-plies 6-9"), io.Discard)
	if err != nil || got.recipe.RandomPlies != (selfplay.PlyRange{Min: 6, Max: 9}) {
		t.Fatalf("parseGamesRequest = %+v, %v, want 6 to 9 random plies", got, err)
	}
	if _, err := parseGamesRequest(strings.Fields("-out dir -random-plies six"), io.Discard); err == nil {
		t.Error("random plies that are no count are accepted")
	}
}

func TestBadGamesRequestsAreRejected(t *testing.T) {
	tests := []struct {
		args string
		want error
	}{
		{"", errNoDirectory},
		{"-out d extra", errArguments},
		{"-out d -games 0", errGames},
		{"-out d -games 1500", errGames},
		{"-out d -games 10001000", errGames},
		{"-out d -nodes 0", selfplay.ErrNodes},
		{"-out d -nodes 4000 -soft-nodes 4001", selfplay.ErrSoftNodes},
		{"-out d -ply-cap 8", selfplay.ErrPlyCap},
		{"-out d -random-plies 9-6", selfplay.ErrRandomPlies},
		{"-out d -random-plies 6-41", selfplay.ErrRandomPlies},
		{"-out d -random-plies 6-9 -ply-cap 9", selfplay.ErrPlyCap},
		{"-out d -workers 0", errWorkers},
		{"-out d -book b -starts s", selfplay.ErrBookStarts},
		{"-out d -starts s -attacking-rate 1", selfplay.ErrBranchRate},
		{"-out d -locked-rate 20001", selfplay.ErrBranchRate},
		{"-out d -attacking-rate 1 -ply-cap 32", selfplay.ErrBranchRate},
	}
	for _, tt := range tests {
		if _, err := parseGamesRequest(strings.Fields(tt.args), io.Discard); !errors.Is(err, tt.want) {
			t.Errorf("%q: %v, want %v", tt.args, err, tt.want)
		}
	}
}

func runGames(t *testing.T, args ...string) error {
	t.Helper()
	return run(append([]string{"games", "-games", "1000", "-nodes", "20", "-ply-cap", "30", "-workers", "4"}, args...),
		io.Discard, io.Discard)
}

func TestGamesAreWrittenAndAnInterruptedRunResumesToTheSameFiles(t *testing.T) {
	dir := t.TempDir()
	if err := runGames(t, "-out", dir); err != nil {
		t.Fatal(err)
	}
	chunk := chunkPath(dir, 0)
	first, err := os.ReadFile(chunk)
	if err != nil {
		t.Fatal(err)
	}
	requireSums(t, dir, headerName, filepath.Base(chunk))
	interrupt(t, chunk)
	if err := runGames(t, "-out", dir); err != nil {
		t.Fatal(err)
	}
	if again, err := os.ReadFile(chunk); err != nil || !bytes.Equal(again, first) {
		t.Fatalf("the resumed chunk differs: %v", err)
	}
	if err := runGames(t, "-out", dir, "-seed", "2"); !errors.Is(err, errOtherRun) {
		t.Fatalf("another seed into the same directory: %v, want %v", err, errOtherRun)
	}
}

func requireSums(t *testing.T, dir string, names ...string) {
	t.Helper()
	sums, err := os.ReadFile(filepath.Join(dir, sumsName))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if !bytes.Contains(sums, []byte("  "+name+"\n")) {
			t.Fatalf("%s = %q, want a line for %s", sumsName, sums, name)
		}
	}
}

func interrupt(t *testing.T, chunk string) {
	t.Helper()
	if err := os.Remove(chunk); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(chunk+partialSuffix, []byte("cut short"), fileMode); err != nil {
		t.Fatal(err)
	}
}

func TestTheSummaryAndThePGNReadTheGamesPlayed(t *testing.T) {
	dir := playedGames(t)
	var summary strings.Builder
	if err := run([]string{"games-summary", dir}, &summary, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(summary.String(), "nodes 20\n") || !strings.Contains(summary.String(), "games 1000\n") {
		t.Fatalf("summary %q, want the header and 1000 games", summary.String())
	}
	var pgn strings.Builder
	if err := run([]string{"games-pgn", "-first", "998", "-count", "2", dir}, &pgn, io.Discard); err != nil {
		t.Fatal(err)
	}
	if games := strings.Count(pgn.String(), "[Event "); games != 2 || !strings.Contains(pgn.String(), `[Round "999"]`) {
		t.Fatalf("PGN holds %d games, want games 998 and 999:\n%s", games, pgn.String())
	}
	for _, args := range [][]string{{"-first", "999", "-count", "2", dir}, {"-count", "0", dir}} {
		if err := run(append([]string{"games-pgn"}, args...), io.Discard, io.Discard); !errors.Is(err, errPGNRange) {
			t.Errorf("games-pgn %q: %v, want %v", args, err, errPGNRange)
		}
	}
}

func TestGameReadersNeedADirectory(t *testing.T) {
	if err := run([]string{"games-summary"}, io.Discard, io.Discard); !errors.Is(err, errSummaryUsage) {
		t.Errorf("games-summary without a directory: %v, want %v", err, errSummaryUsage)
	}
	if err := run([]string{"games-pgn"}, io.Discard, io.Discard); !errors.Is(err, errPGNUsage) {
		t.Errorf("games-pgn without a directory: %v, want %v", err, errPGNUsage)
	}
}
