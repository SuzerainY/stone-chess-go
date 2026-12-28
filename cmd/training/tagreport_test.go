package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/internal/training/tagreport"
)

var reportedPositions = regexp.MustCompile(`(?m)^positions (\d+)$`)

func tagReport(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := run(append([]string{"tag-report"}, args...), &out, io.Discard)
	return out.String(), err
}

func positionsIn(t *testing.T, report string) int {
	t.Helper()
	m := reportedPositions.FindStringSubmatch(report)
	if m == nil {
		t.Fatalf("no positions line in\n%s", report)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func tagCountIn(t *testing.T, report string, tag positiontags.Tag) int {
	t.Helper()
	m := regexp.MustCompile(`(?m)^` + tag.String() + ` +(\d+) `).FindStringSubmatch(report)
	if m == nil {
		t.Fatalf("no count for %s in\n%s", tag, report)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func selectedTags(t *testing.T, dir string, set netdata.Set) []positiontags.Set {
	t.Helper()
	header, err := readHeader(dir)
	if err != nil {
		t.Fatal(err)
	}
	selector, err := selectorFor(dir, &header.Recipe, set)
	if err != nil {
		t.Fatal(err)
	}
	var tagger positiontags.Tagger
	var sets []positiontags.Set
	for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
		games, err := readChunk(dir, &header.Recipe, chunk)
		if err != nil {
			t.Fatal(err)
		}
		for i := range games {
			selector.Select(&games[i], func(r *netdata.Record) { sets = append(sets, tagger.Of(r.Position)) })
		}
	}
	return sets
}

func TestTagReportCountsEachTagOverEveryPositionOfTheSet(t *testing.T) {
	games := labelledGames(t)
	for set := range netdata.NumSets {
		report, err := tagReport(t, "-set", set.String(), games)
		if err != nil {
			t.Fatal(err)
		}
		records := len(expectedNetData(t, games)[set]) / netdata.BulletSize
		sets := selectedTags(t, games, set)
		if got := positionsIn(t, report); got != records || len(sets) != records {
			t.Fatalf("%v: reported %d positions, tagged %d, the set holds %d", set, got, len(sets), records)
		}
		for tag := range positiontags.NumTags {
			want := 0
			for _, s := range sets {
				want += indicatorOf(s.Has(tag))
			}
			if got := tagCountIn(t, report, tag); got != want {
				t.Errorf("%v: %s counted %d, want %d", set, tag, got, want)
			}
		}
	}
}

func TestTagReportHeadNamesTheTagsTheSourceTheSetAndTheSample(t *testing.T) {
	games := labelledGames(t)
	report, err := tagReport(t, "-one-in", "3", "-seed", "7", games)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile(filepath.Join(games, headerName))
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := positiontags.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	head := fmt.Sprintf("tags %s %s, source %x, set train, sample 1-in-3 seed 7\n", positiontags.Version,
		fingerprint[:shortFingerprint], sha256.Sum256(header))
	if !strings.HasPrefix(report, head) {
		t.Errorf("report starts %q, want %q", report[:min(len(report), len(head))], head)
	}
}

func TestTagReportCountsTheRecordsItsSampleTakes(t *testing.T) {
	games := labelledGames(t)
	report, err := tagReport(t, "-one-in", "3", "-seed", "7", games)
	if err != nil {
		t.Fatal(err)
	}
	records := len(expectedNetData(t, games)[netdata.Train]) / netdata.BulletSize
	sample, want := tagreport.Sample{OneIn: 3, Seed: 7}, 0
	for record := range uint64(records) {
		want += indicatorOf(sample.Takes(record))
	}
	if got := positionsIn(t, report); got != want || want == 0 || want == records {
		t.Errorf("counted %d of %d records, the sample takes %d", got, records, want)
	}
}

func writeValues(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "values.tsv")
	if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTagReportJoinsEachValueToItsRecord(t *testing.T) {
	games := labelledGames(t)
	values := writeValues(t, "values net-error validation\n0\t1\n2\t3\n")
	report, err := tagReport(t, "-set", "validation", "-one-in", "1000000", "-values", values, games)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report, "\nvalues net-error ") || !strings.Contains(report, "\nvalues 2, mean 2.0000 ") {
		t.Errorf("the report does not join the two values:\n%s", report)
	}
}

func TestTagReportRefuses(t *testing.T) {
	games := labelledGames(t)
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no games", nil, errTagReportUsage},
		{"an unknown set", []string{"-set", "test", games}, errTagReportUsage},
		{"no sample", []string{"-one-in", "0", games}, errOneIn},
		{
			"a net's error on the train set",
			[]string{"-values", writeValues(t, "values net-error train\n"), games},
			tagreport.ErrNetErrorOnTrain,
		},
		{
			"another set's values",
			[]string{"-values", writeValues(t, "values depth-gain validation\n"), games},
			tagreport.ErrOtherSet,
		},
		{
			"a value past the set",
			[]string{"-values", writeValues(t, "values depth-gain train\n99999999\t1\n"), games},
			tagreport.ErrUnjoined,
		},
	}
	for _, c := range cases {
		if _, err := tagReport(t, c.args...); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}
