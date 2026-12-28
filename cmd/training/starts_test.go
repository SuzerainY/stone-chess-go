package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positions"
)

const testPerPool = "5"

func drawAttackStartsOf(games, out string, stdout io.Writer) error {
	return run([]string{"attack-starts", "-out", out, "-per-pool", testPerPool, games}, stdout, io.Discard)
}

func TestAttackStartsComeFromTrainingGamesAndNameTheirRunAndScore(t *testing.T) {
	games := playedGames(t)
	out := filepath.Join(t.TempDir(), "starts.txt")
	var report strings.Builder
	if err := drawAttackStartsOf(games, out, &report); err != nil {
		t.Fatal(err)
	}
	text := readText(t, out)
	head, starts, err := positions.ParseStarts(text)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(readText(t, filepath.Join(games, headerName))))
	want := positions.StartsHead{Games: hex.EncodeToString(sum[:]), Nodes: 20, Seed: defaultStartsSeed, PerPool: 5}
	if head != want || len(starts) > 10 || !strings.Contains(report.String(), "\ndrawn "+poolCounts(starts)+"\n") {
		t.Errorf("head %+v and %d starts, reported %q; want head %+v", head, len(starts), report.String(), want)
	}
	for _, s := range starts {
		if s.Game%positions.HeldOutEvery == 0 {
			t.Errorf("start from held-out game %d", s.Game)
		}
	}
}

func TestAttackStartsAreTheSameEachTimeAndGoOnlyIntoANewFile(t *testing.T) {
	games := playedGames(t)
	out := filepath.Join(t.TempDir(), "starts.txt")
	if err := drawAttackStartsOf(games, out, io.Discard); err != nil {
		t.Fatal(err)
	}
	text := readText(t, out)
	again := filepath.Join(t.TempDir(), "starts.txt")
	if err := drawAttackStartsOf(games, again, io.Discard); err != nil || readText(t, again) != text {
		t.Errorf("a second draw differs: %v", err)
	}
	if err := drawAttackStartsOf(games, out, io.Discard); err == nil {
		t.Error("starts were written over an existing file")
	}
}

func TestAttackStartsWantANewFileAGamesDirectoryAndADraw(t *testing.T) {
	for _, c := range []struct {
		args string
		want error
	}{
		{"", errStartsUsage},
		{"games", errStartsUsage},
		{"-out new", errStartsUsage},
		{"-out new games extra", errStartsUsage},
		{"-out new -per-pool 0 games", errStartsPerPool},
	} {
		err := run(append([]string{"attack-starts"}, strings.Fields(c.args)...), io.Discard, io.Discard)
		if !errors.Is(err, c.want) {
			t.Errorf("%q: %v, want %v", c.args, err, c.want)
		}
	}
}

func TestAttackStartsRefuseToWriteNoStarts(t *testing.T) {
	games := t.TempDir()
	args := []string{"games", "-out", games, "-games", "1000", "-nodes", "20", "-ply-cap", "20", "-workers", "4"}
	if err := run(args, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	err := drawAttackStartsOf(games, filepath.Join(t.TempDir(), "starts.txt"), io.Discard)
	if !errors.Is(err, errNoStarts) {
		t.Errorf("games that end before ply %d: %v, want %v", positions.FirstStartPly, err, errNoStarts)
	}
}
