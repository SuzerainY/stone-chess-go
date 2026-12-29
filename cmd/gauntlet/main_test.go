package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/gauntlet"
)

func TestBadCommandLinesAreRejected(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no command", nil, errCommand},
		{"unknown command", []string{"check"}, errCommand},
		{"prepare without arguments", []string{"prepare"}, errPrepare},
		{"prepare with two arguments", []string{"prepare", "engines.tsv", "stone.exe"}, errPrepare},
		{"prepare with four arguments", []string{"prepare", "a", "b", "c", "d"}, errPrepare},
		{"estimate with one argument", []string{"estimate", "engines.tsv"}, errEstimate},
		{"estimate with three arguments", []string{"estimate", "a", "b", "c"}, errEstimate},
		{"blocks with one argument", []string{"blocks", "engines.tsv"}, errBlocks},
		{"blocks with three arguments", []string{"blocks", "a", "b", "c"}, errBlocks},
	}
	for _, c := range cases {
		if err := run(context.Background(), c.args, &strings.Builder{}); !errors.Is(err, c.want) {
			t.Errorf("%s: run = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestPrintSlugsWritesOneSlugPerLine(t *testing.T) {
	var out strings.Builder
	if err := printSlugs(&out, []string{"rustic-alpha-2", "halogen3-0"}); err != nil {
		t.Fatalf("printSlugs: %v", err)
	}
	if got, want := out.String(), "rustic-alpha-2\nhalogen3-0\n"; got != want {
		t.Errorf("printed %q, want %q", got, want)
	}
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func oneAnchorRun(t *testing.T, ending string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	engine, err := filepath.Abs("/a.exe")
	if err != nil {
		t.Fatal(err)
	}
	sum := strings.Repeat("ab", 32)
	engines := filepath.Join(dir, "engines.tsv")
	writeFile(t, engines, "name\tccrl\terror\tsha256\tpath\toptions\nStone\t\t\t\t\nA\t1800\t20\t"+sum+"\t"+engine+"\n")
	events := []string{`{"event":"tournament_started","schema":1,"version":"1.8.3","total_games":4}`}
	games := []struct {
		round         int
		white, result string
	}{{1, "Stone", "1-0"}, {1, "A", "1/2-1/2"}, {2, "Stone", "0-1"}, {2, "A", "1-0"}}
	for i, g := range games {
		black := map[string]string{"Stone": "A", "A": "Stone"}[g.white]
		events = append(events,
			fmt.Sprintf(`{"event":"game_started","game":%d,"round":%d,"white":%q,"black":%q,"start_fen":"x",`+
				`"opening":["e2e4"]}`, i+1, g.round, g.white, black),
			fmt.Sprintf(`{"event":"game_finished","game":%d,"result":%q,"termination":"normal"}`, i+1, g.result))
	}
	events = append(events, fmt.Sprintf(`{"event":"tournament_finished","reason":%q}`, ending))
	writeFile(t, filepath.Join(dir, "run", "a", gauntlet.IdentityFile), "same\n")
	writeFile(t, filepath.Join(dir, "run", "a", gauntlet.EventsFile), strings.Join(events, "\n")+"\n")
	writeFile(t, filepath.Join(dir, "run", "a", gauntlet.BlockFile),
		"start 2026-12-09T20:00:00Z\nat start: idle\nsample 2026-12-09T20:00:00Z: idle"+
			"\nend 2026-12-09T20:01:00Z\nat end: idle\n")
	return engines, filepath.Join(dir, "run")
}

func TestEstimatePrintsTheReportAndFailsAnInvalidRun(t *testing.T) {
	cases := []struct {
		ending string
		want   error
		last   string
	}{
		{"completed", nil, "CCRL Blitz estimate: 1711.3 "},
		{"interrupted", errInvalid, "FAIL"},
	}
	for _, c := range cases {
		engines, runDir := oneAnchorRun(t, c.ending)
		var out strings.Builder
		err := run(context.Background(), []string{"estimate", engines, runDir}, &out)
		if !errors.Is(err, c.want) || !strings.Contains(out.String(), c.last) {
			t.Errorf("ending %q: run = %v, printed\n%s\nwant %v and %q", c.ending, err, out.String(), c.want, c.last)
		}
	}
}

func TestPreparePassesOnTheEngineListError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "engines.tsv")
	var out strings.Builder
	err := run(context.Background(), []string{"prepare", missing, "stone.exe", t.TempDir()}, &out)
	if !errors.Is(err, os.ErrNotExist) || out.Len() != 0 {
		t.Errorf("run = %v, printed %q; want ErrNotExist and nothing printed", err, out.String())
	}
}

func TestBlocksPrintsEachBlocksState(t *testing.T) {
	cases := map[string]string{"completed": "a valid\n", "interrupted": "a invalid the block ended with "}
	for ending, want := range cases {
		engines, runDir := oneAnchorRun(t, ending)
		var out strings.Builder
		if err := run(context.Background(), []string{"blocks", engines, runDir}, &out); err != nil {
			t.Fatalf("ending %q: run = %v", ending, err)
		}
		if !strings.HasPrefix(out.String(), want) {
			t.Errorf("ending %q: printed %q, want a line starting %q", ending, out.String(), want)
		}
	}
}

func TestBlocksPassesOnTheEngineListError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "engines.tsv")
	var out strings.Builder
	err := run(context.Background(), []string{"blocks", missing, t.TempDir()}, &out)
	if !errors.Is(err, os.ErrNotExist) || out.Len() != 0 {
		t.Errorf("run = %v, printed %q; want ErrNotExist and nothing printed", err, out.String())
	}
}
