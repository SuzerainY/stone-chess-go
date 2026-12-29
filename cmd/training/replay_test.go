package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/labelreplay"
)

func replayOfRun(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := run(append([]string{"label-replay", "-labels", "50", "-cut", "10", "-workers", "2"}, args...), &out,
		io.Discard)
	return out.String(), err
}

func TestTheLabelReplayIsTheHeaderTheCountsThenTheReport(t *testing.T) {
	games := labelledGames(t)
	replay, err := replayOfRun(t, games)
	if err != nil {
		t.Fatal(err)
	}
	header := readText(t, filepath.Join(games, headerName))
	body, found := strings.CutPrefix(replay, header)
	if !found || !strings.HasPrefix(body, "seed 1, of ") || !strings.Contains(body, "\nlabels ") ||
		!strings.Contains(body, "\ngame checkmate within ") {
		t.Fatalf("replay %q, want the header, the seed and counts, then the report", replay)
	}
}

func TestTheToolChecksAHeaderAgainstABenchItRuns(t *testing.T) {
	args := []string{"label-replay", "-labels", "50", "-cut", "10", "-workers", "2", labelledGames(t)}
	if err := runTool(args, io.Discard, io.Discard); err != nil {
		t.Fatalf("the tool's own run of label-replay refuses a run of this engine: %v", err)
	}
}

func TestTheLabelReplayRefusesARunWithoutLabels(t *testing.T) {
	if _, err := replayOfRun(t, playedGames(t)); !errors.Is(err, labelreplay.ErrUnlabelled) {
		t.Errorf("err = %v, want %v", err, labelreplay.ErrUnlabelled)
	}
}

func TestTheLabelReplayRefusesAnotherEnginesRun(t *testing.T) {
	games := copyOfRun(t, labelledGames(t))
	path := filepath.Join(games, headerName)
	header := readText(t, path)
	other := strings.Replace(header, "\nbench ", "\nbench 1", 1)
	if err := os.WriteFile(path, []byte(other), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := replayOfRun(t, games); !errors.Is(err, errOtherEngine) {
		t.Errorf("err = %v, want %v", err, errOtherEngine)
	}
}

func TestTheLabelReplayNeedsGames(t *testing.T) {
	games := copyOfRun(t, labelledGames(t))
	if err := os.Remove(chunkPath(games, 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := replayOfRun(t, games); !errors.Is(err, errNoGames) {
		t.Errorf("replay of a run with no chunk: %v, want %v", err, errNoGames)
	}
}

func TestTheLabelReplayWantsOneGamesDirectoryAndSensibleCounts(t *testing.T) {
	for _, args := range []string{"", "games more", "-labels -1 games", "-cut -1 games", "-workers 0 games"} {
		err := run(append([]string{"label-replay"}, strings.Fields(args)...), io.Discard, io.Discard)
		if !errors.Is(err, errReplayUsage) {
			t.Errorf("label-replay %q: %v, want %v", args, err, errReplayUsage)
		}
	}
}
