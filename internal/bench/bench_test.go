package bench

import (
	"bytes"
	"testing"
	"time"
)

func TestWriteFormat(t *testing.T) {
	var out bytes.Buffer
	Write(&out, Result{Nodes: 1500, Elapsed: 500 * time.Millisecond})
	if got, want := out.String(), "1500 nodes 3000 nps\n"; got != want {
		t.Fatalf("Write = %q, want %q", got, want)
	}
}

func TestNPSZeroElapsed(t *testing.T) {
	if got := (Result{Nodes: 10}).NPS(); got != 0 {
		t.Fatalf("NPS with zero elapsed = %d, want 0", got)
	}
}

func TestRunIsDeterministic(t *testing.T) {
	if a, b := Run().Nodes, Run().Nodes; a != b {
		t.Fatalf("two runs gave %d and %d nodes", a, b)
	}
}
