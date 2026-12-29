package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/gamereview"
)

const games = "../../internal/gamereview/testdata/scan"

func TestScanWritesItsTablesAndReportsTheCount(t *testing.T) {
	var out strings.Builder
	dir := filepath.Join(t.TempDir(), "out")
	args := []string{"scan", "-out", dir, "-since", "2026-12-01T00:00:00Z", games}
	if err := run(t.Context(), args, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got, want := out.String(), "scanned 6 games\n"; got != want {
		t.Errorf("printed %q, want %q", got, want)
	}
}

func TestParseScanReadsTheSelection(t *testing.T) {
	sel, out, err := parseScan([]string{"-out", "o", "-since", "2026-12-08T10:00:00Z", "-game", "abcd1234", "a", "b"})
	want := gamereview.Selection{
		Paths: []string{"a", "b"}, Since: time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC), Game: "abcd1234",
	}
	if err != nil || out != "o" || sel.Game != want.Game || !sel.Since.Equal(want.Since) ||
		strings.Join(sel.Paths, ",") != "a,b" {
		t.Errorf("parseScan = %+v, %q, %v; want %+v, \"o\"", sel, out, err, want)
	}
}

func TestBadCommandLinesAreRejected(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no command", nil, errCommand},
		{"unknown command", []string{"review"}, errCommand},
		{"no -out", []string{"scan", games}, errOut},
		{"no input", []string{"scan", "-out", "o"}, errInputs},
	}
	for _, c := range cases {
		if err := run(t.Context(), c.args, &strings.Builder{}); !errors.Is(err, c.want) {
			t.Errorf("%s: run = %v, want %v", c.name, err, c.want)
		}
	}
	for _, args := range [][]string{{"scan", "-since", "yesterday", "-out", "o", games}, {"scan", "-bogus"}} {
		if err := run(t.Context(), args, &strings.Builder{}); err == nil {
			t.Errorf("run(%q) succeeded", args)
		}
	}
}

func TestParseBatchReadsTheOracleAndItsDefaults(t *testing.T) {
	a, err := parseBatch([]string{"-out", "o", "-oracle", "engine", "-option", "SyzygyPath=/tb", "-option", "X=", "g"})
	want := gamereview.Oracle{
		Path: "engine", Nodes: 1_000_000, RecheckNodes: 10_000_000, Hash: 256, Jobs: 1,
		Options: []gamereview.Option{{Name: "SyzygyPath", Value: "/tb"}, {Name: "X", Value: ""}},
	}
	if err != nil || a.out != "o" || !reflect.DeepEqual(a.oracle, want) || strings.Join(a.sel.Paths, ",") != "g" {
		t.Errorf("parseBatch = %+v, %v; want oracle %+v", a, err, want)
	}
	a, err = parseBatch([]string{
		"-out", "o", "-oracle", "e", "-nodes", "5", "-recheck-nodes", "50", "-hash", "64", "-jobs", "4", "g",
	})
	if err != nil || a.oracle.Nodes != 5 || a.oracle.RecheckNodes != 50 || a.oracle.Hash != 64 || a.oracle.Jobs != 4 {
		t.Errorf("parseBatch = %+v, %v; want nodes 5, recheck nodes 50, hash 64, jobs 4", a.oracle, err)
	}
}

func TestBadBatchCommandLinesAreRejected(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no oracle", []string{"-out", "o", "g"}, errOracle},
		{"zero nodes", []string{"-out", "o", "-oracle", "e", "-nodes", "0", "g"}, errPositive},
		{"zero recheck nodes", []string{"-out", "o", "-oracle", "e", "-recheck-nodes", "0", "g"}, errPositive},
		{"zero hash", []string{"-out", "o", "-oracle", "e", "-hash", "0", "g"}, errPositive},
		{"zero jobs", []string{"-out", "o", "-oracle", "e", "-jobs", "0", "g"}, errPositive},
		{"option without =", []string{"-out", "o", "-oracle", "e", "-option", "Hash", "g"}, errOption},
		{"option without a name", []string{"-out", "o", "-oracle", "e", "-option", "=1", "g"}, errOption},
		{"no -out", []string{"-oracle", "e", "g"}, errOut},
		{"no input", []string{"-out", "o", "-oracle", "e"}, errInputs},
	}
	for _, c := range cases {
		if _, err := parseBatch(c.args); !errors.Is(err, c.want) {
			t.Errorf("%s: parseBatch = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestOptionRefusesWhatBatchOwnsInAnyCase(t *testing.T) {
	cases := map[string]string{
		"Threads=4": "use -jobs", "threads=1": "use -jobs", "HASH=64": "use -hash", "MultiPV=2": "batch sets it",
	}
	for option, instead := range cases {
		_, err := parseBatch([]string{"-out", "o", "-oracle", "e", "-option", option, "g"})
		if !errors.Is(err, errOwned) || !strings.Contains(err.Error(), instead) {
			t.Errorf("-option %s: parseBatch = %v, want %v saying %q", option, err, errOwned, instead)
		}
	}
}

func TestBatchReportsAnOracleThatWillNotStart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	missing := filepath.Join(t.TempDir(), "no-such-engine")
	err := run(t.Context(), []string{"batch", "-out", dir, "-oracle", missing, "-since", "2026-12-01T00:00:00Z", games},
		&strings.Builder{})
	if err == nil {
		t.Fatal("run succeeded with a missing oracle")
	}
	if _, statErr := os.Stat(dir); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("output directory left behind: %v", statErr)
	}
}

const matchGames = "../../internal/gamereview/testdata/match/games.pgn"

func TestParseMatchReadsTheOracleAndTheInputs(t *testing.T) {
	a, err := parseMatch([]string{
		"-out", "o", "-oracle", "e", "-nodes", "250000", "-recheck-nodes", "2500000",
		"-jobs", "6", "-option", "SyzygyPath=/tb", "a.pgn", "b",
	})
	want := gamereview.Oracle{
		Path: "e", Nodes: 250_000, RecheckNodes: 2_500_000, Hash: 256, Jobs: 6,
		Options: []gamereview.Option{{Name: "SyzygyPath", Value: "/tb"}},
	}
	if err != nil || a.out != "o" || !reflect.DeepEqual(a.oracle, want) || strings.Join(a.paths, ",") != "a.pgn,b" {
		t.Errorf("parseMatch = %+v, %v; want oracle %+v, paths a.pgn,b", a, err, want)
	}
}

func TestBadMatchCommandLinesAreRejected(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no oracle", []string{"-out", "o", "g"}, errOracle},
		{"zero nodes", []string{"-out", "o", "-oracle", "e", "-nodes", "0", "g"}, errPositive},
		{"owned option", []string{"-out", "o", "-oracle", "e", "-option", "MultiPV=2", "g"}, errOwned},
		{"no -out", []string{"-oracle", "e", "g"}, errOut},
		{"no input", []string{"-out", "o", "-oracle", "e"}, errInputs},
	}
	for _, c := range cases {
		if _, err := parseMatch(c.args); !errors.Is(err, c.want) {
			t.Errorf("%s: parseMatch = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestMatchRefusesTheLichessSelectionFlags(t *testing.T) {
	for _, selection := range [][]string{{"-since", "2026-12-01T00:00:00Z"}, {"-game", "abcd1234"}} {
		args := append([]string{"-out", "o", "-oracle", "e"}, append(selection, "g")...)
		if _, err := parseMatch(args); err == nil {
			t.Errorf("parseMatch(%q) succeeded", args)
		}
	}
}

func TestMatchReportsAnOracleThatWillNotStart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	missing := filepath.Join(t.TempDir(), "no-such-engine")
	args := []string{"match", "-out", dir, "-oracle", missing, matchGames}
	if err := run(t.Context(), args, &strings.Builder{}); err == nil {
		t.Fatal("run succeeded with a missing oracle")
	}
	if _, statErr := os.Stat(dir); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("output directory left behind: %v", statErr)
	}
}
