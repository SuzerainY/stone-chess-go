package bench

import (
	"fmt"
	"time"
)

type Result struct {
	Nodes   uint64
	Elapsed time.Duration
}

func Run() Result {
	start := time.Now()
	return Result{Elapsed: time.Since(start)}
}

func (r Result) NPS() uint64 {
	return uint64(float64(r.Nodes) / max(r.Elapsed, time.Nanosecond).Seconds())
}

func (r Result) String() string {
	return fmt.Sprintf("%d nodes %d nps", r.Nodes, r.NPS())
}
