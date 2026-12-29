package searchstats

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/bench"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

func TestWriteGivesTheSecondSearchesTheReductionsThePruningsTheWindowsTheExtensionsAndEachMovesCutoffs(t *testing.T) {
	r := bench.Result{
		Nodes:      1000,
		Researches: search.Researches{Searched: 20, FailedLow: 3},
		Reductions: search.Reductions{Reduced: 400, Verified: 30, FailedHigh: 12},
		Extended:   60,
	}
	r.Prunings.ReverseFutility[1], r.Prunings.ReverseFutility[6] = 40, 10
	r.Prunings.LateMoves[1], r.Prunings.LateMoves[4] = 300, 20
	r.Prunings.LosingCaptures[2] = 30
	r.Widenings = search.Widenings{{14, 2, 0}, {2, 1, 0}, {0, 0, 1}}
	r.Cutoffs[search.HashMoveCutoff][0] = 5
	r.Cutoffs[search.NoisyCutoff][0] = 2
	r.Cutoffs[search.QuietCutoff][1] = 2
	r.Cutoffs[search.QuietCutoff][search.CutoffSlots-1] = 1
	var out strings.Builder
	if err := Write(&out, &r); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	want := map[int]string{
		0: "bench: 1000 nodes, 10 beta cutoffs in the main search",
		1: "second searches: 20, 2.00% per node, 3 failing low",
		2: "reductions: 400 moves reduced, 30 verified at full depth, 12 failing high, " +
			"3.00% of those reduced",
		3: "reverse futility: 50 nodes pruned, 5.00% of nodes, by depth 1: 40, 6: 10",
		4: "late moves: 320 quiet moves skipped, 32.00% per node, by depth 1: 300, 4: 20",
		5: "losing captures: 30 skipped, 3.00% per node, by depth 2: 30",
		6: "aspiration windows: 20 depths, 6 searched again, 30.00% of those depths, " +
			"4 failing low, 4 failing high, 2 both, 1 opened below, 1 opened above",
		7:                      "check extensions: 60 nodes in check searched at their own depth, 6.00% of nodes",
		8:                      strings.TrimSuffix(cutoffHeader, "\n"),
		9:                      "1\t5\t2\t0\t7\t70.00%\t0.00%",
		10:                     "2\t0\t0\t2\t2\t90.00%\t66.67%",
		11:                     "3\t0\t0\t0\t0\t90.00%\t66.67%",
		8 + search.CutoffSlots: "16+\t0\t0\t1\t1\t100.00%\t100.00%",
	}
	if len(lines) != 9+search.CutoffSlots {
		t.Fatalf("the report has %d lines, want %d:\n%s", len(lines), 9+search.CutoffSlots, out.String())
	}
	for i, line := range want {
		if lines[i] != line {
			t.Errorf("line %d is %q, want %q", i, lines[i], line)
		}
	}
}

func TestSharesOfNoCutoffsAreBlank(t *testing.T) {
	var out strings.Builder
	if err := Write(&out, &bench.Result{}); err != nil {
		t.Fatal(err)
	}
	blanks := []string{
		"\n1\t0\t0\t0\t0\t-\t-\n",
		"reverse futility: 0 nodes pruned, - of nodes, by depth none\n",
		"late moves: 0 quiet moves skipped, - per node, by depth none\n",
		"losing captures: 0 skipped, - per node, by depth none\n",
		"aspiration windows: 0 depths, 0 searched again, - of those depths, ",
		"check extensions: 0 nodes in check searched at their own depth, - of nodes\n",
	}
	for _, blank := range blanks {
		if !strings.Contains(out.String(), blank) {
			t.Errorf("a report without cutoffs lacks %q:\n%s", blank, out.String())
		}
	}
}

type failingWriter struct{}

var errWrite = errors.New("disk full")

func (failingWriter) Write([]byte) (int, error) {
	return 0, errWrite
}

func TestWriteReturnsTheWritersError(t *testing.T) {
	if err := Write(failingWriter{}, &bench.Result{}); !errors.Is(err, errWrite) {
		t.Fatalf("a failing writer gives %v, want %v", err, errWrite)
	}
}
