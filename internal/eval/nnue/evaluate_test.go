package nnue

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

const (
	goldenPath   = "testdata/toy-256.golden"
	mirroredPath = "testdata/mirrored.txt"
	floatMargin  = 10
)

type golden struct {
	fen       string
	reference int
	trainer   float64
}

func fields(t *testing.T, path string, want int) [][]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var lines [][]string
	for line := range strings.Lines(string(data)) {
		parts := strings.Split(strings.TrimSuffix(line, "\n"), " | ")
		if len(parts) != want {
			t.Fatalf("%s: %q has %d fields, want %d", path, line, len(parts), want)
		}
		lines = append(lines, parts)
	}
	return lines
}

func goldens(t *testing.T) []golden {
	t.Helper()
	var gs []golden
	for _, parts := range fields(t, goldenPath, 3) {
		reference, err := strconv.Atoi(parts[1])
		if err != nil {
			t.Fatal(err)
		}
		trainer, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			t.Fatal(err)
		}
		gs = append(gs, golden{parts[0], reference, trainer})
	}
	return gs
}

func (n *Net) scoreFEN(t *testing.T, fen string) int {
	t.Helper()
	p := parsed(t, fen)
	var a Accumulator
	n.Refresh(&a, &p)
	return n.Evaluate(&a, p.Side())
}

func TestEvaluateMatchesBulletsReferenceInferenceExactly(t *testing.T) {
	n := toyNet(t)
	for _, g := range goldens(t) {
		if got := n.scoreFEN(t, g.fen); got != g.reference {
			t.Errorf("%s: %d, bullet's reference inference %d", g.fen, got, g.reference)
		}
	}
}

func TestEvaluateIsWithinTenCentipawnsOfTheTrainersFloatOutput(t *testing.T) {
	n := toyNet(t)
	for _, g := range goldens(t) {
		if got := n.scoreFEN(t, g.fen); math.Abs(float64(got)-g.trainer) > floatMargin {
			t.Errorf("%s: %d, the trainer's float output %.2f", g.fen, got, g.trainer)
		}
	}
}

func TestAPositionAndItsColourFlipScoreTheSameForTheSideToMove(t *testing.T) {
	n := toyNet(t)
	for _, pair := range fields(t, mirroredPath, 2) {
		if a, b := n.scoreFEN(t, pair[0]), n.scoreFEN(t, pair[1]); a != b {
			t.Errorf("%s scores %d, its flip %s scores %d", pair[0], a, pair[1], b)
		}
	}
}

func TestRefreshAndEvaluateAllocateNothing(t *testing.T) {
	n := toyNet(t)
	p := parsed(t, kiwipete)
	var a Accumulator
	allocs := testing.AllocsPerRun(100, func() {
		n.Refresh(&a, &p)
		n.Evaluate(&a, p.Side())
	})
	if allocs != 0 {
		t.Fatalf("%v allocations a run, want 0", allocs)
	}
}

func BenchmarkRefresh(b *testing.B) {
	n, p := toyNet(b), parsed(b, kiwipete)
	var a Accumulator
	for b.Loop() {
		n.Refresh(&a, &p)
	}
}

func BenchmarkEvaluate(b *testing.B) {
	n, p := toyNet(b), parsed(b, kiwipete)
	var a Accumulator
	n.Refresh(&a, &p)
	for b.Loop() {
		n.Evaluate(&a, p.Side())
	}
}

func TestEvaluateOfTheLargestSumIsTheTrueValueNotAWrappedOne(t *testing.T) {
	n, err := Parse(syntheticNetFile(QA, maxOutputWeight), toyScale)
	if err != nil {
		t.Fatal(err)
	}
	const perspectiveSum = Hidden * QA * QA * maxOutputWeight
	if perspectiveSum > math.MaxInt32 {
		t.Fatalf("one perspective's largest sum %d does not fit in int32", perspectiveSum)
	}
	want := 2 * perspectiveSum / QA * toyScale / (QA * QB)
	if got := n.scoreFEN(t, kiwipete); got != want {
		t.Fatalf("%d, want the true value %d", got, want)
	}
}
