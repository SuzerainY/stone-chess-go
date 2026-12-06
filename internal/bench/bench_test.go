package bench

import (
	"testing"
	"time"
)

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

func TestRunIsDeterministic(t *testing.T) {
	if a, b := Run().Nodes, Run().Nodes; a != b {
		t.Fatalf("two runs gave %d and %d nodes", a, b)
	}
}
