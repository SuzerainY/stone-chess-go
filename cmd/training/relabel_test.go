package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/relabel"
)

func relabelOf(games, out, nodes, softNodes string) error {
	return run([]string{"relabel", "-nodes", nodes, "-soft-nodes", softNodes, "-out", out, "-workers", "3", games},
		io.Discard, io.Discard)
}

func relabelledName(set netdata.Set) string {
	return set.String() + relabelledSuffix + netDataSuffix
}

func TestRelabelAtTheRunsOwnLimitsWritesNetdatasPositionsTwice(t *testing.T) {
	games := labelledGames(t)
	dir := t.TempDir()
	plain, again := filepath.Join(dir, "netdata"), filepath.Join(dir, "relabelled")
	if err := writeNetDataOf(games, plain); err != nil {
		t.Fatal(err)
	}
	if err := relabelOf(games, again, "20", "10"); err != nil {
		t.Fatal(err)
	}
	for set := range netdata.NumSets {
		want := readBytes(t, filepath.Join(plain, set.String()+netDataSuffix))
		for _, name := range []string{set.String() + netDataSuffix, relabelledName(set)} {
			if got := readBytes(t, filepath.Join(again, name)); len(want) == 0 || !bytes.Equal(got, want) {
				t.Fatalf("%s: %d bytes, want netdata's %d", name, len(got), len(want))
			}
		}
	}
	summary := string(readBytes(t, filepath.Join(again, netDataSummaryName)))
	if !strings.Contains(summary, "relabelled at nodes 20, soft-nodes 10\n") {
		t.Fatalf("the summary names no limits:\n%s", summary)
	}
}

func TestRelabelWritesTheSamePositionsUnderTheNewScores(t *testing.T) {
	out := filepath.Join(t.TempDir(), "relabelled")
	if err := relabelOf(labelledGames(t), out, "200", "50"); err != nil {
		t.Fatal(err)
	}
	for set := range netdata.NumSets {
		original := readBytes(t, filepath.Join(out, set.String()+netDataSuffix))
		relabelled := readBytes(t, filepath.Join(out, relabelledName(set)))
		if len(original) == 0 || len(original) != len(relabelled) {
			t.Fatalf("%v: %d and %d bytes, want two sets of the same positions", set, len(original), len(relabelled))
		}
		changed := scoresChanged(t, set, original, relabelled)
		if set == netdata.Train && changed == 0 {
			t.Fatal("no training position got a new score at four times the nodes")
		}
	}
}

func scoresChanged(t *testing.T, set netdata.Set, original, relabelled []byte) int {
	t.Helper()
	changed := 0
	for at := 0; at < len(original); at += netdata.BulletSize {
		a, errA := netdata.ParseBullet(original[at : at+netdata.BulletSize])
		b, errB := netdata.ParseBullet(relabelled[at : at+netdata.BulletSize])
		if err := errors.Join(errA, errB); err != nil {
			t.Fatalf("%v: position %d: %v", set, at/netdata.BulletSize, err)
		}
		changed += indicatorOf(a.Score != b.Score)
		b.Score = a.Score
		if a != b {
			t.Fatalf("%v: position %d differs beyond its score", set, at/netdata.BulletSize)
		}
	}
	return changed
}

func TestRelabelRefusesLimitsThatCannotLabelAndAnOutputThatExists(t *testing.T) {
	games := labelledGames(t)
	dir := t.TempDir()
	if err := relabelOf(games, filepath.Join(dir, "a"), "50", "50"); !errors.Is(err, relabel.ErrLimits) {
		t.Fatalf("soft limit equal to the hard one: got %v, want %v", err, relabel.ErrLimits)
	}
	exists := filepath.Join(dir, "exists")
	if err := os.Mkdir(exists, directoryMode); err != nil {
		t.Fatal(err)
	}
	if err := relabelOf(games, exists, "200", "50"); err == nil {
		t.Fatal("relabelled into a directory that exists")
	}
	if err := run([]string{"relabel", "-nodes", "200", "-soft-nodes", "50", games}, io.Discard, io.Discard); !errors.Is(
		err, errRelabelUsage) {
		t.Fatalf("no -out: got %v, want %v", err, errRelabelUsage)
	}
}
