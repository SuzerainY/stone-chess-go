package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/drawnendings"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/imbalance"
)

const (
	drawnRookPawnFEN = "8/8/4k3/8/3P4/8/1R6/4K2r w - - 0 1"
	drawnBaseline    = "-25"
)

func readTestDrawnEndings(t *testing.T, path string) drawnendings.File {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := drawnendings.Parse(string(text))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestDrawnPositionsWritesTheHeldOutGamesEndingsAndTheirCount(t *testing.T) {
	out := filepath.Join(t.TempDir(), "drawn.txt")
	var summary strings.Builder
	args := []string{"drawn-positions", "-out", out, labelledGames(t)}
	if err := run(args, &summary, io.Discard); err != nil {
		t.Fatal(err)
	}
	f := readTestDrawnEndings(t, out)
	if f.Labelled || len(f.Positions) == 0 || summary.String() != "candidates "+strconv.Itoa(len(f.Positions))+"\n" {
		t.Fatalf("summary %q for %d positions", summary.String(), len(f.Positions))
	}
	if err := run(args, io.Discard, io.Discard); err == nil {
		t.Error("drawn-positions wrote over a file that exists")
	}
}

func TestDrawnLabelWritesTheFileThenFailsWhenASectionIsShort(t *testing.T) {
	in := writeTestFile(t, "drawn.txt", "")
	out := filepath.Join(t.TempDir(), "labelled.txt")
	err := run([]string{"drawn-label", "-out", out, in}, io.Discard, io.Discard)
	if !errors.Is(err, drawnendings.ErrShort) {
		t.Fatalf("got %v, want %v", err, drawnendings.ErrShort)
	}
	if f := readTestDrawnEndings(t, out); !f.Labelled || len(f.Positions) != 0 {
		t.Fatalf("wrote %+v", f)
	}
	if err := run([]string{"drawn-label", "-out", out, in}, io.Discard, io.Discard); !errors.Is(err, os.ErrExist) {
		t.Fatalf("a second label into the same file: %v, want %v", err, os.ErrExist)
	}
}

func TestDrawnProbeReportsTheNetAgainstTheStoredBaseline(t *testing.T) {
	labelled := writeTestFile(t, "labelled.txt", "evaluation "+imbalance.BaselineEvaluation+"\n"+
		"KRPvKR\t3\t"+drawnRookPawnFEN+"\tdraw\t"+drawnBaseline+"\n")
	var report strings.Builder
	if err := run([]string{"drawn-probe", "-net", toyNet, "-scale", toyScale, labelled}, &report,
		io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\nnet ", "\nscale 145\n", "up-to-5-men kept 1 cap 500 minimum 200 FLAG too-few\n",
		"up-to-5-men all kept 1 baseline-mean-absolute 25.0 baseline-mean-signed -25.0 ",
		"up-to-5-men KRPvKR queried 1 not-draw 0 kept 1 below 5\n",
	} {
		if !strings.Contains(report.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, report.String())
		}
	}
}

func TestTheDrawnCommandsRefuseBadArguments(t *testing.T) {
	unlabelled := writeTestFile(t, "drawn.txt", "KRPvKR\t3\t"+drawnRookPawnFEN+"\n")
	for _, c := range []struct {
		args []string
		want error
	}{
		{[]string{"drawn-positions", "-out", "x"}, errDrawnPositionsUsage},
		{[]string{"drawn-positions", "dir"}, errDrawnPositionsUsage},
		{[]string{"drawn-label", unlabelled}, errDrawnLabelUsage},
		{[]string{"drawn-probe", "-net", toyNet, unlabelled}, errDrawnProbeUsage},
		{[]string{"drawn-probe", "-scale", toyScale, unlabelled}, errDrawnProbeUsage},
		{[]string{"drawn-probe", "-net", toyNet, "-scale", toyScale, unlabelled}, drawnendings.ErrUnlabelled},
	} {
		if err := run(c.args, io.Discard, io.Discard); !errors.Is(err, c.want) {
			t.Errorf("%q: %v, want %v", c.args, err, c.want)
		}
	}
}
