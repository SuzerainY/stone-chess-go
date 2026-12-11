package bench

import (
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const fingerprint = 5_075_709

func TestString(t *testing.T) {
	r := Result{Nodes: 1500, Elapsed: 500 * time.Millisecond}
	if got, want := r.String(), "1500 nodes 3000 nps"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestNPSWithZeroElapsedIsFinite(t *testing.T) {
	if got, want := (Result{Nodes: 10}).NPS(), uint64(10_000_000_000); got != want {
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

func freshSearcherNodes(t *testing.T) uint64 {
	t.Helper()
	boards, err := parsePositions()
	if err != nil {
		t.Fatal(err)
	}
	var nodes uint64
	for i := range boards {
		limits := search.Limits{Depth: Depth, Nodes: search.NoNodeLimit}
		nodes += search.NewSearcher(ignoreInfo, time.Now, search.DefaultHashMB).Search(&boards[i], &limits).Nodes
	}
	return nodes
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
	if fresh := freshSearcherNodes(t); fresh != fingerprint {
		t.Fatalf("a fresh Searcher per position counts %d nodes, want the reused Searcher's %d", fresh, fingerprint)
	}
}

func BenchmarkRun(b *testing.B) {
	for b.Loop() {
		if _, err := Run(search.DefaultHashMB); err != nil {
			b.Fatal(err)
		}
	}
}
