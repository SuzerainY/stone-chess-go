package bench

import (
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const fingerprint = 2_984_948

func TestString(t *testing.T) {
	r := Result{Nodes: 1500, Elapsed: 500 * time.Millisecond}
	if got, want := r.String(), "1500 nodes 3000 nps"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestNPSWithZeroElapsedIsFinite(t *testing.T) {
	r := Result{Nodes: 10}
	if got, want := r.NPS(), uint64(10_000_000_000); got != want {
		t.Fatalf("NPS() = %d, want %d", got, want)
	}
}

func TestEveryPositionParsesAndHasALabel(t *testing.T) {
	labels := make([]string, 0, len(positions))
	for _, pos := range &positions {
		if _, err := board.ParseFEN(pos.fen); err != nil || pos.label == "" {
			t.Errorf("%q %q: %v", pos.label, pos.fen, err)
		}
		labels = append(labels, pos.label)
	}
	slices.Sort(labels)
	if len(slices.Compact(labels)) != len(positions) {
		t.Errorf("the %d labels are not distinct", len(positions))
	}
}

func freshSearcherResult(t *testing.T) Result {
	t.Helper()
	boards, err := parsePositions()
	if err != nil {
		t.Fatal(err)
	}
	var r Result
	for i := range boards {
		limits := search.Limits{Depth: Depth, Nodes: search.NoNodeLimit}
		s := search.NewSearcher(ignoreInfo, time.Now, search.DefaultHashMB)
		r.Nodes += s.Search(&boards[i], &limits).Nodes
		r.addCounts(s)
	}
	return r
}

func sameCounts(a, b *Result) bool {
	return a.Cutoffs == b.Cutoffs && a.Researches == b.Researches && a.Reductions == b.Reductions &&
		a.Prunings == b.Prunings && a.Widenings == b.Widenings
}

func TestBenchCountIsTheFingerprint(t *testing.T) {
	first, errFirst := Run(search.DefaultHashMB)
	second, errSecond := Run(search.DefaultHashMB)
	if errFirst != nil || errSecond != nil {
		t.Fatal(errFirst, errSecond)
	}
	if first.Nodes != fingerprint || second.Nodes != fingerprint {
		t.Fatalf("bench counts %d and %d nodes, want %d on every run and machine",
			first.Nodes, second.Nodes, fingerprint)
	}
	fresh := freshSearcherResult(t)
	if fresh.Nodes != fingerprint {
		t.Fatalf("a fresh Searcher per position counts %d nodes, want the reused Searcher's %d",
			fresh.Nodes, fingerprint)
	}
	if !sameCounts(&fresh, &first) || !sameCounts(&first, &second) {
		t.Fatal("the cutoff, second-search, reduction, pruning or widening counts differ between runs or " +
			"from a fresh Searcher per position")
	}
}

func TestTheBenchReachesTheAspirationWindows(t *testing.T) {
	r, err := Run(search.DefaultHashMB)
	if err != nil {
		t.Fatal(err)
	}
	if r.Widenings.AtLeast(0, 0) == 0 {
		t.Fatal("the bench searched no depth with a window, so its count cannot show a change to them")
	}
}

func TestTheBenchStartsAPositionPastTheFiftyMoveKnee(t *testing.T) {
	boards, err := parsePositions()
	if err != nil {
		t.Fatal(err)
	}
	latest := 0
	for i := range boards {
		latest = max(latest, boards[i].Halfmove())
	}
	if latest <= search.FiftyMoveKnee {
		t.Fatalf("no bench position starts past halfmove clock %d, so its count cannot show the fifty-move scale",
			search.FiftyMoveKnee)
	}
}

func deepestAct(byDepth []uint64) int {
	deepest := 0
	for depth, acts := range byDepth {
		if acts > 0 {
			deepest = depth
		}
	}
	return deepest
}

func TestEveryPruningRuleActsOnlyWellBelowTheRoot(t *testing.T) {
	const pliesAbove = 3
	r, err := Run(search.DefaultHashMB)
	if err != nil {
		t.Fatal(err)
	}
	rules := map[string][]uint64{
		"reverse futility pruning": r.Prunings.ReverseFutility[:],
		"late move pruning":        r.Prunings.LateMoves[:],
		"SEE pruning":              r.Prunings.LosingCaptures[:],
	}
	for rule, byDepth := range rules {
		if deepest := deepestAct(byDepth); deepest == 0 || deepest > Depth-pliesAbove {
			t.Errorf("%s acts up to depth %d; want it to act, and no deeper than Depth - %d = %d",
				rule, deepest, pliesAbove, Depth-pliesAbove)
		}
	}
}

func BenchmarkRun(b *testing.B) {
	for b.Loop() {
		if _, err := Run(search.DefaultHashMB); err != nil {
			b.Fatal(err)
		}
	}
}
