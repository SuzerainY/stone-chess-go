package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

func typeCounts(t *testing.T, args ...string) error {
	t.Helper()
	return run(append([]string{"type-counts"}, args...), io.Discard, io.Discard)
}

type publishedCounts struct {
	total int
	types [positiontypes.NumTags]int
}

func ofCounts(t *testing.T, games string) publishedCounts {
	t.Helper()
	var counts publishedCounts
	header, err := readHeader(games)
	if err != nil {
		t.Fatal(err)
	}
	selector, err := selectorFor(games, &header.Recipe, netdata.Train)
	if err != nil {
		t.Fatal(err)
	}
	var tagger positiontypes.Tagger
	err = eachChunk(games, &header.Recipe, func(gs []selfplay.Game) error {
		for i := range gs {
			selector.Select(&gs[i], func(rec *netdata.Record) {
				s := tagger.Of(rec.Position)
				counts.total++
				for tag := range positiontypes.NumTags {
					counts.types[tag] += indicatorOf(s.Has(tag))
				}
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return counts
}

func TestTypeCountsAtThePublishedLimitsAreOfsCounts(t *testing.T) {
	games, out := labelledGames(t), filepath.Join(t.TempDir(), "counts")
	if err := typeCounts(t, "-out", out, "-commit", "abc123", games); err != nil {
		t.Fatal(err)
	}
	counts := ofCounts(t, games)
	if counts.total == 0 {
		t.Fatal("the training set holds no position")
	}
	types := strings.Split(strings.TrimSuffix(string(readBytes(t, filepath.Join(out, typesFileName))), "\n"), "\n")
	for tag := range positiontypes.NumTags {
		fields := strings.Split(types[tag+1], "\t")
		if want := strconv.Itoa(counts.types[tag]); fields[1] != tag.String() || fields[3] != want ||
			fields[4] != strconv.Itoa(counts.total) {
			t.Errorf("types.tsv line %q, want %s with %s of %d", types[tag+1], tag, want, counts.total)
		}
	}
	steps := strings.Split(strings.TrimSuffix(string(readBytes(t, filepath.Join(out, stepsFileName))), "\n"), "\n")
	for i, s := range positiontypes.Steps() {
		if fields := strings.Split(steps[i+1], "\t"); fields[7] != strconv.Itoa(counts.types[s.Tag]) {
			t.Errorf("steps.tsv line %q, want the published count %d of %s", steps[i+1], counts.types[s.Tag], s.Tag)
		}
	}
}

func TestTypeCountsRunFileNamesTheListTheGamesAndTheCommit(t *testing.T) {
	games, out := labelledGames(t), filepath.Join(t.TempDir(), "counts")
	if err := typeCounts(t, "-out", out, "-commit", "abc123", games); err != nil {
		t.Fatal(err)
	}
	list, err := positiontypes.ThisList()
	if err != nil {
		t.Fatal(err)
	}
	written := string(readBytes(t, filepath.Join(out, countsRunFileName)))
	total := ofCounts(t, games).total
	for _, want := range []string{
		"list " + list.Version + "\n", "fingerprint " + list.Fingerprint + "\n",
		"games " + sha256Text(readBytes(t, filepath.Join(games, headerName))) + "\n",
		"selection " + typeCountsSelection + "\n", "commit abc123\n", fmt.Sprintf("positions %d\n", total),
	} {
		if !strings.Contains(written, want) {
			t.Errorf("run.txt\n%s\nholds no %q", written, want)
		}
	}
	for _, name := range []string{pairsFileName, printedPairsFileName} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Error(err)
		}
	}
}

func TestTypeCountsRefusesBeforeReadingTheGames(t *testing.T) {
	out, missing := filepath.Join(t.TempDir(), "counts"), filepath.Join(t.TempDir(), "no-games")
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no out", []string{"-commit", "abc"}, errTypeCountsUsage},
		{"no commit", []string{"-out", out}, errTypeCountsUsage},
		{"an existing out", []string{"-out", t.TempDir(), "-commit", "abc"}, os.ErrExist},
	}
	for _, c := range cases {
		if err := typeCounts(t, append(c.args, missing)...); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}
