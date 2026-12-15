package bench

import (
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const fingerprint = 1_315_068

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
		cutoffs, researches := s.Cutoffs(), s.Researches()
		r.Cutoffs.Add(&cutoffs)
		r.Researches.Add(&researches)
	}
	return r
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
	if fresh.Cutoffs != first.Cutoffs || first.Cutoffs != second.Cutoffs ||
		fresh.Researches != first.Researches || first.Researches != second.Researches {
		t.Fatal("the cutoff or second-search counts differ between runs or from a fresh Searcher per position")
	}
}

func BenchmarkRun(b *testing.B) {
	for b.Loop() {
		if _, err := Run(search.DefaultHashMB); err != nil {
			b.Fatal(err)
		}
	}
}
