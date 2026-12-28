package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positions"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/texel"
)

var labelledPositions = [positions.NumSets]string{
	positions.Train: "r1bqk1nr/pppp1ppp/2n5/2b1p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4 1-0\n" +
		"8/5k2/8/3R4/8/2r5/5PK1/8 b - - 3 41 1/2-1/2\n" +
		"8/p7/8/8/8/8/6Pk/K7 w - - 0 50 0-1\n",
	positions.HeldOut: "rnbqkb1r/pppp1ppp/5n2/4p3/4P3/2N5/PPPP1PPP/R1BQKBNR w KQkq - 2 3 1/2-1/2\n",
}

func positionsDirectory(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for set, text := range labelledPositions {
		path := filepath.Join(dir, positions.Set(set).String()+positionsSuffix)
		if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestTexelKReportsTheScaleAndItsLoss(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"texel-k", positionsDirectory(t)}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if fields := strings.Fields(out.String()); len(fields) != 4 || fields[0] != "k" || fields[2] != "loss" {
		t.Errorf("texel-k wrote %q", out.String())
	}
}

func TestTexelFitWritesWeightsThatGoBackToGo(t *testing.T) {
	dir := positionsDirectory(t)
	weights := filepath.Join(t.TempDir(), "weightvalues.go")
	var out bytes.Buffer
	args := []string{"texel-fit", "-k", "0.007", "-out", weights, "-epochs", "3", "-workers", "2", dir}
	if err := run(args, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	report := out.String()
	if !strings.HasPrefix(report, "start train ") || !strings.Contains(report, "chose pull ") ||
		!strings.Contains(report, "\nheld-out exact 0.") {
		t.Errorf("texel-fit wrote %q", report)
	}
	written, err := os.ReadFile(weights)
	if err != nil {
		t.Fatal(err)
	}
	current := eval.CurrentWeights()
	if unchanged, err := texel.GoSource(&current); err != nil || bytes.Equal(written, unchanged) ||
		!bytes.HasPrefix(written, []byte("package eval\n")) {
		t.Errorf("wrote %q", written)
	}
}

func TestTexelFitAddsANewTermInTwoStages(t *testing.T) {
	dir := positionsDirectory(t)
	weights := filepath.Join(t.TempDir(), "weightvalues.go")
	var out bytes.Buffer
	args := []string{"texel-fit", "-k", "0.007", "-out", weights, "-new", "danger", "-epochs", "3", "-workers", "2"}
	args = append(args, dir)
	if err := run(args, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	report := out.String()
	base := strings.Index(report, "fit the base, without danger\n")
	alone := strings.Index(report, "fit danger alone\n")
	if base < 0 || alone < base || strings.Count(report, "chose pull ") != 2 || !strings.Contains(report, "\ngain ") {
		t.Errorf("texel-fit -new danger wrote %q", report)
	}
	pulls := strings.Count(report[alone:], "\npull ")
	if pulls == 0 || strings.Count(report, "\nweights danger#0 ") != pulls {
		t.Errorf("texel-fit -new danger listed the danger weights for some of its %d pulls: %q", pulls, report)
	}
	if _, err := os.Stat(weights); err != nil {
		t.Error(err)
	}
}

func TestBadTexelRequestsAreRefused(t *testing.T) {
	dir := positionsDirectory(t)
	tests := []struct {
		args string
		want error
	}{
		{"texel-k", errTexelKUsage},
		{"texel-k a b", errTexelKUsage},
		{"texel-fit -k 0.007 " + dir, errTexelFitUsage},
		{"texel-fit -k 0.007 -out w.go", errTexelFitUsage},
		{"texel-fit -out w.go " + dir, errFitSettings},
		{"texel-fit -k 0.007 -epochs 0 -out w.go " + dir, errFitSettings},
		{"texel-fit -k 0.007 -rate 0 -out w.go " + dir, errFitSettings},
		{"texel-fit -k 0.007 -workers 0 -out w.go " + dir, errWorkers},
		{"texel-fit -k 0.007 -new shelter -out w.go " + dir, texel.ErrUnknownTerm},
	}
	for _, tt := range tests {
		if err := run(strings.Fields(tt.args), io.Discard, io.Discard); !errors.Is(err, tt.want) {
			t.Errorf("%q: %v, want %v", tt.args, err, tt.want)
		}
	}
}

func TestTexelNeedsBothSets(t *testing.T) {
	dir := positionsDirectory(t)
	if err := os.Remove(filepath.Join(dir, positions.HeldOut.String()+positionsSuffix)); err != nil {
		t.Fatal(err)
	}
	args := []string{"texel-fit", "-k", "0.007", "-out", filepath.Join(t.TempDir(), "w.go"), dir}
	if err := run(args, io.Discard, io.Discard); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a fit with no held-out positions: %v, want %v", err, os.ErrNotExist)
	}
}
