package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

func writeNetDataOf(games, out string) error {
	return run([]string{"netdata", "-out", out, games}, io.Discard, io.Discard)
}

func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func readText(t *testing.T, path string) string {
	t.Helper()
	return string(readBytes(t, path))
}

func expectedNetData(t *testing.T, dir string) [netdata.NumSets][]byte {
	t.Helper()
	header, err := readHeader(dir)
	if err != nil {
		t.Fatal(err)
	}
	train, err := netdata.NewSelector(&header.Recipe)
	if err != nil {
		t.Fatal(err)
	}
	selectors := [netdata.NumSets]*netdata.Selector{netdata.Train: train}
	var want [netdata.NumSets][]byte
	for set := range netdata.NumSets {
		if set == netdata.Validation {
			selectors[set] = train.Validation()
		}
		for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
			games, err := readChunk(dir, &header.Recipe, chunk)
			if err != nil {
				t.Fatal(err)
			}
			for i := range games {
				selectors[set].Select(&games[i], func(r *netdata.Record) {
					b := netdata.BulletBoardOf(r)
					want[set] = b.Append(want[set])
				})
			}
		}
	}
	return want
}

func TestNetDataWritesEachSetsSelectedPositionsAsBulletBoards(t *testing.T) {
	games := labelledGames(t)
	out := filepath.Join(t.TempDir(), "netdata")
	if err := writeNetDataOf(games, out); err != nil {
		t.Fatal(err)
	}
	want := expectedNetData(t, games)
	for set := range netdata.NumSets {
		got := readBytes(t, filepath.Join(out, set.String()+netDataSuffix))
		if len(got) == 0 || !bytes.Equal(got, want[set]) {
			t.Fatalf("%v: wrote %d bytes, want the %d of its selected positions", set, len(got), len(want[set]))
		}
		for at := 0; at < len(got); at += netdata.BulletSize {
			if _, err := netdata.ParseBullet(got[at : at+netdata.BulletSize]); err != nil {
				t.Fatalf("%v: record %d: %v", set, at/netdata.BulletSize, err)
			}
		}
	}
	if partial, err := filepath.Glob(filepath.Join(out, "*"+partialSuffix)); err != nil || len(partial) != 0 {
		t.Errorf("left %v behind: %v", partial, err)
	}
}

func TestTheNetDataSummaryIsTheHeaderThenEachSetsCounts(t *testing.T) {
	games := labelledGames(t)
	out := filepath.Join(t.TempDir(), "netdata")
	if err := writeNetDataOf(games, out); err != nil {
		t.Fatal(err)
	}
	summary := readText(t, filepath.Join(out, netDataSummaryName))
	header := readText(t, filepath.Join(games, headerName))
	if !strings.HasPrefix(summary, header+"set train\n") || !strings.Contains(summary, "\nset validation\n") {
		t.Fatalf("summary %q does not start with the games header and name both sets", summary)
	}
	for set := range netdata.NumSets {
		records := len(readBytes(t, filepath.Join(out, set.String()+netDataSuffix))) / netdata.BulletSize
		if kept := keptIn(t, summary, set); kept != records {
			t.Errorf("%v: the summary counts %d kept, the file holds %d", set, kept, records)
		}
	}
}

func keptIn(t *testing.T, summary string, set netdata.Set) int {
	t.Helper()
	_, section, _ := strings.Cut(summary, fmt.Sprintf("set %v\n", set))
	total := 0
	for e := range selfplay.PlyCap {
		var n int
		_, after, _ := strings.Cut(section, fmt.Sprintf("kept %v ", e))
		if _, err := fmt.Sscan(after, &n); err != nil {
			t.Fatalf("%v: no kept count for %v: %v", set, e, err)
		}
		total += n
	}
	return total
}

func TestNetDataRefusesARunWithoutLabels(t *testing.T) {
	err := writeNetDataOf(playedGames(t), filepath.Join(t.TempDir(), "netdata"))
	if !errors.Is(err, netdata.ErrUnlabelled) {
		t.Errorf("err = %v, want %v", err, netdata.ErrUnlabelled)
	}
}

func TestNetDataGoesOnlyIntoANewDirectory(t *testing.T) {
	if err := writeNetDataOf(labelledGames(t), t.TempDir()); err == nil {
		t.Error("positions were written into a directory that already existed")
	}
}

func TestNetDataNeedsGames(t *testing.T) {
	games := copyOfRun(t, labelledGames(t))
	if err := os.Remove(chunkPath(games, 0)); err != nil {
		t.Fatal(err)
	}
	if err := writeNetDataOf(games, filepath.Join(t.TempDir(), "netdata")); !errors.Is(err, errNoGames) {
		t.Errorf("netdata from a run with no chunk: %v, want %v", err, errNoGames)
	}
}

func TestNetDataWantsANewDirectoryAndOneGamesDirectory(t *testing.T) {
	for _, args := range []string{"", "games", "-out new", "-out new games more"} {
		err := run(append([]string{"netdata"}, strings.Fields(args)...), io.Discard, io.Discard)
		if !errors.Is(err, errNetDataUsage) {
			t.Errorf("%q: %v, want %v", args, err, errNetDataUsage)
		}
	}
}
