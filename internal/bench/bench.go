// Package bench runs the fixed benchmark that identifies an engine build.
//
// The node count it prints is a fingerprint of the engine's search: any
// change that alters search behaviour changes it, and pure refactors and
// speed-ups do not. Every commit on main records it in a "Bench:" line
// (CONTRIBUTING.md, section 3.5), and CI checks that line.
package bench

import (
	"fmt"
	"io"
	"time"
)

// Result is the outcome of one benchmark run.
type Result struct {
	Nodes   uint64
	Elapsed time.Duration
}

// NPS returns nodes per second, or 0 if no time elapsed.
func (r Result) NPS() uint64 {
	if r.Elapsed <= 0 {
		return 0
	}
	return uint64(float64(r.Nodes) / r.Elapsed.Seconds())
}

// Run searches every benchmark position and returns the totals.
//
// The engine has no search yet (Roadmap Phase 2), so there are no
// positions and the node count is 0.
func Run() Result {
	start := time.Now()
	var nodes uint64
	return Result{Nodes: nodes, Elapsed: time.Since(start)}
}

// Write prints the result. The last line, "<nodes> nodes <nps> nps", is the
// format OpenBench and the CI bench check read; keep it stable.
func Write(w io.Writer, r Result) {
	fmt.Fprintf(w, "%d nodes %d nps\n", r.Nodes, r.NPS())
}
