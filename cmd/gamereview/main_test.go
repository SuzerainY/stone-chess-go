package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/gamereview"
)

const games = "../../internal/gamereview/testdata/scan"

func TestScanWritesItsTablesAndReportsTheCount(t *testing.T) {
	var out strings.Builder
	dir := filepath.Join(t.TempDir(), "out")
	if err := run([]string{"scan", "-out", dir, "-since", "2026-12-01T00:00:00Z", games}, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got, want := out.String(), "scanned 5 games\n"; got != want {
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
		{"unknown command", []string{"batch"}, errCommand},
		{"no -out", []string{"scan", games}, errOut},
		{"no input", []string{"scan", "-out", "o"}, errInputs},
	}
	for _, c := range cases {
		if err := run(c.args, &strings.Builder{}); !errors.Is(err, c.want) {
			t.Errorf("%s: run = %v, want %v", c.name, err, c.want)
		}
	}
	for _, args := range [][]string{{"scan", "-since", "yesterday", "-out", "o", games}, {"scan", "-bogus"}} {
		if err := run(args, &strings.Builder{}); err == nil {
			t.Errorf("run(%q) succeeded", args)
		}
	}
}
