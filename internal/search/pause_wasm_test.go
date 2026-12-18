//go:build js && wasm

package search

import (
	"sync/atomic"
	"syscall/js"
	"testing"
	"time"
)

const (
	stopAfterMilliseconds = 200
	stopWithin            = 500 * time.Millisecond
)

func TestAWasmSearchStopsWhenAJavaScriptTimerAsksIt(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	var asked atomic.Int64
	timer := js.FuncOf(func(js.Value, []js.Value) any {
		asked.Store(time.Now().UnixNano())
		s.Stop()
		return nil
	})
	defer timer.Release()
	js.Global().Call("setTimeout", timer, stopAfterMilliseconds)
	got := s.Search(&p, &Limits{Depth: MaxPly, Nodes: runawayNodes})
	if asked.Load() == 0 || got.Nodes >= runawayNodes {
		t.Fatalf("the search ran %d nodes and the timer never ran: the search did not pause", got.Nodes)
	}
	latency := time.Since(time.Unix(0, asked.Load()))
	t.Logf("stopped %v after the timer, at depth %d and %d nodes", latency, got.Depth, got.Nodes)
	if latency > stopWithin {
		t.Fatalf("the search stopped %v after the timer, want within %v", latency, stopWithin)
	}
}

func TestAWasmSearchAllocatesNothingBetweenItsPauses(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.pause.last = time.Now().Add(time.Hour)
	p := positionAfter(t, suiteFENs[1], "")
	limits := Limits{Depth: firstWindowedDepth, Nodes: NoNodeLimit}
	if allocs := testing.AllocsPerRun(5, func() { s.NewGame(); s.Search(&p, &limits) }); allocs != 0 {
		t.Fatalf("a depth-%d wasm search that does not pause allocates %v times", firstWindowedDepth, allocs)
	}
}

func TestAWasmPollPausesOnlyOnceItsIntervalHasPassed(t *testing.T) {
	p := newPauser()
	start := p.last
	p.poll()
	if p.last != start {
		t.Fatalf("a poll right after the last pause paused")
	}
	p.last = start.Add(-pauseEvery)
	p.poll()
	if !p.last.After(start) {
		t.Fatalf("a poll %v after the last pause did not pause", pauseEvery)
	}
}
