package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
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

func tagCountIn(t *testing.T, report string, tag positiontypes.Tag) int {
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

type labelledSetTags [netdata.NumSets][]positiontypes.Set

var sharedLabelledTags = sync.OnceValues(tagLabelledSets)

func tagLabelledSets() (labelledSetTags, error) {
	var tags labelledSetTags
	dir, err := sharedLabelled()
	if err != nil {
		return tags, err
	}
	header, err := readHeader(dir)
	if err != nil {
		return tags, err
	}
	train, err := netdata.NewSelector(&header.Recipe)
	if err != nil {
		return tags, err
	}
	err = tagSelected(dir, &header.Recipe, train, &tags[netdata.Train])
	if err != nil {
		return tags, err
	}
	return tags, tagSelected(dir, &header.Recipe, train.Validation(), &tags[netdata.Validation])
}

func tagSelected(dir string, r *selfplay.Recipe, selector *netdata.Selector, sets *[]positiontypes.Set) error {
	var tagger positiontypes.Tagger
	return eachChunk(dir, r, func(games []selfplay.Game) error {
		for i := range games {
			selector.Select(&games[i], func(rec *netdata.Record) { *sets = append(*sets, tagger.Of(rec.Position)) })
		}
		return nil
	})
}

func labelledTags(t *testing.T, set netdata.Set) []positiontypes.Set {
	t.Helper()
	tags, err := sharedLabelledTags()
	if err != nil {
		t.Fatal(err)
	}
	return tags[set]
}

func TestTagReportNamesItsSourceCountsEachTagOverItsSampleAndJoinsEachValueToItsRecord(t *testing.T) {
	games := labelledGames(t)
	sets, sample := labelledTags(t, netdata.Train), tagreport.Sample{OneIn: 3, Seed: 7}
	values := writeValues(t, fmt.Sprintf("values depth-gain train\n0\t1\n2\t3\n%d\t5\n", len(sets)-1))
	report, err := tagReport(t, "-one-in", "3", "-seed", "7", "-values", values, games)
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := positiontypes.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	head := fmt.Sprintf("tags %s %s, source %s, set train, sample 1-in-3 seed 7\nvalues depth-gain %s\n",
		positiontypes.Version, fingerprint[:shortFingerprint],
		sha256Text(readBytes(t, filepath.Join(games, headerName))), sha256Text(readBytes(t, values)))
	if !strings.HasPrefix(report, head) {
		t.Errorf("report starts %q, want %q", report[:min(len(report), len(head))], head)
	}
	if !strings.Contains(report, "\nvalues 3, mean 3.0000 ") {
		t.Errorf("the report does not join the three values:\n%s", report)
	}
	checkSampledCounts(t, report, sets, sample)
}

func checkSampledCounts(t *testing.T, report string, sets []positiontypes.Set, sample tagreport.Sample) {
	t.Helper()
	var taken []positiontypes.Set
	for record, s := range sets {
		if sample.Takes(uint64(record)) {
			taken = append(taken, s)
		}
	}
	if got := positionsIn(t, report); got != len(taken) || len(taken) == 0 || len(taken) == len(sets) {
		t.Fatalf("counted %d of %d records, the sample takes %d", got, len(sets), len(taken))
	}
	for tag := range positiontypes.NumTags {
		if got, want := tagCountIn(t, report, tag), countOf(taken, tag); got != want {
			t.Errorf("%s counted %d, want %d", tag, got, want)
		}
	}
}

func countOf(sets []positiontypes.Set, tag positiontypes.Tag) int {
	n := 0
	for _, s := range sets {
		n += indicatorOf(s.Has(tag))
	}
	return n
}

func writeValues(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "values.tsv")
	if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTagReportRefuses(t *testing.T) {
	games := labelledGames(t)
	pastValidation := len(labelledTags(t, netdata.Validation))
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
			"a value just past the validation set",
			[]string{
				"-set", "validation", "-one-in", "1000000",
				"-values", writeValues(t, fmt.Sprintf("values net-error validation\n%d\t1\n", pastValidation)), games,
			},
			tagreport.ErrUnjoined,
		},
	}
	for _, c := range cases {
		if _, err := tagReport(t, c.args...); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}
