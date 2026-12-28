package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/labelstats"
)

func labelsSummaryOf(t *testing.T, games string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := run([]string{"labels-summary", games}, &out, io.Discard)
	return out.String(), err
}

func TestTheLabelsSummaryIsTheHeaderThenEveryGroup(t *testing.T) {
	games := labelledGames(t)
	summary, err := labelsSummaryOf(t, games)
	if err != nil {
		t.Fatal(err)
	}
	header := readText(t, filepath.Join(games, headerName))
	body, found := strings.CutPrefix(summary, header)
	if !found {
		t.Fatalf("summary %q does not start with the games header", summary)
	}
	lines := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	if len(lines) != int(labelstats.NumGroups) || !strings.HasPrefix(lines[labelstats.All], "all: labels ") ||
		strings.HasPrefix(lines[labelstats.All], "all: labels 0,") {
		t.Fatalf("summary body %q, want a line for each group and labels in all", body)
	}
}

func TestTheLabelsSummaryRefusesARunWithoutLabels(t *testing.T) {
	if _, err := labelsSummaryOf(t, playedGames(t)); !errors.Is(err, labelstats.ErrUnlabelled) {
		t.Errorf("err = %v, want %v", err, labelstats.ErrUnlabelled)
	}
}

func TestTheLabelsSummaryNeedsGames(t *testing.T) {
	games := copyOfRun(t, labelledGames(t))
	if err := os.Remove(chunkPath(games, 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := labelsSummaryOf(t, games); !errors.Is(err, errNoGames) {
		t.Errorf("labels summary of a run with no chunk: %v, want %v", err, errNoGames)
	}
}

func TestTheLabelsSummaryWantsOneGamesDirectory(t *testing.T) {
	for _, args := range []string{"", "games more"} {
		err := run(append([]string{"labels-summary"}, strings.Fields(args)...), io.Discard, io.Discard)
		if !errors.Is(err, errLabelsUsage) {
			t.Errorf("labels-summary %q: %v, want %v", args, err, errLabelsUsage)
		}
	}
}
