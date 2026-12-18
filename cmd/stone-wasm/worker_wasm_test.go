//go:build js && wasm

package main

import (
	"strings"
	"syscall/js"
	"testing"
	"time"
)

const (
	postedCapacity = 4096
	searchFor      = 200 * time.Millisecond
	stopWithin     = 500 * time.Millisecond
	answerWithin   = 10 * time.Second
)

var stopPositions = [...]string{
	"position startpos",
	"position fen r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4",
	"position fen r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
	"position fen 8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
	"position fen 6k1/5ppp/8/8/8/8/5PPP/3R2K1 w - - 0 1",
}

var perftSetups = [...]struct{ position, nodes string }{
	{"position startpos", "Nodes searched: 20"},
	{"position startpos moves e2e4 e7e5 g1f3", "Nodes searched: 29"},
	{"position fen r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", "Nodes searched: 48"},
	{"position fen 8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", "Nodes searched: 14"},
}

type post struct {
	line string
	at   time.Time
}

type worker struct {
	t      *testing.T
	scope  js.Value
	posted chan post
	done   chan error
	funcs  []js.Func

	added, removed js.Value
}

func startWorker(t *testing.T) *worker {
	t.Helper()
	w := &worker{t: t, scope: js.Global().Get("Object").New(), posted: make(chan post, postedCapacity)}
	listening := w.listenThrough(js.Global().Get("EventTarget").New())
	w.scope.Set("postMessage", w.keep(func(_ js.Value, args []js.Value) any {
		select {
		case w.posted <- post{line: args[0].String(), at: time.Now()}:
		default:
			t.Errorf("more than %d lines posted", postedCapacity)
		}
		return nil
	}))
	w.done = make(chan error, 1)
	go func() { w.done <- serve(w.scope) }()
	t.Cleanup(w.release)
	<-listening
	return w
}

func (w *worker) listenThrough(target js.Value) <-chan struct{} {
	listening := make(chan struct{})
	w.scope.Set("addEventListener", w.keep(func(_ js.Value, args []js.Value) any {
		target.Call("addEventListener", args[0], args[1])
		w.added = args[1]
		close(listening)
		return nil
	}))
	w.scope.Set("removeEventListener", w.keep(func(_ js.Value, args []js.Value) any {
		target.Call("removeEventListener", args[0], args[1])
		w.removed = args[1]
		return nil
	}))
	w.scope.Set("dispatchEvent", target.Get("dispatchEvent").Call("bind", target))
	return listening
}

func (w *worker) keep(fn func(js.Value, []js.Value) any) js.Func {
	f := js.FuncOf(fn)
	w.funcs = append(w.funcs, f)
	return f
}

func (w *worker) release() {
	for _, f := range w.funcs {
		f.Release()
	}
}

func message(data any) js.Value {
	return js.Global().Get("MessageEvent").New("message", map[string]any{"data": data})
}

func (w *worker) send(data any) {
	w.scope.Call("dispatchEvent", message(data))
}

func (w *worker) sendLater(line string, after time.Duration) <-chan time.Time {
	sent := make(chan time.Time, 1)
	js.Global().Call("setTimeout", w.keep(func(js.Value, []js.Value) any {
		sent <- time.Now()
		w.send(line)
		return nil
	}), after.Milliseconds())
	return sent
}

func (w *worker) await(prefix string) post {
	w.t.Helper()
	deadline := time.After(answerWithin)
	for {
		select {
		case p := <-w.posted:
			if strings.HasPrefix(p.line, prefix) {
				return p
			}
		case <-deadline:
			w.t.Fatalf("no line starting %q within %v", prefix, answerWithin)
		}
	}
}

func (w *worker) quit() {
	w.t.Helper()
	w.send("quit")
	if err := <-w.done; err != nil {
		w.t.Fatal(err)
	}
}

func TestAWasmWorkerAnswersItsMessagesInOrder(t *testing.T) {
	w := startWorker(t)
	w.send("uci")
	w.await("uciok")
	w.send("isready")
	if p := <-w.posted; p.line != "readyok" {
		t.Fatalf("after isready the worker posted %q, want readyok", p.line)
	}
	for _, setup := range perftSetups {
		w.send(setup.position)
		w.send("go perft 1")
	}
	for _, setup := range perftSetups {
		if got := w.await("Nodes searched").line; got != setup.nodes {
			t.Errorf("%s: posted %q, want %q", setup.position, got, setup.nodes)
		}
	}
	w.quit()
}

func TestAWasmWorkerIgnoresMessagesThatAreNotText(t *testing.T) {
	w := startWorker(t)
	for _, data := range []any{5, nil, js.Undefined(), true, map[string]any{"line": "go depth 1"}} {
		w.send(data)
	}
	w.send("isready")
	if p := <-w.posted; p.line != "readyok" {
		t.Fatalf("first line posted is %q, want readyok", p.line)
	}
	w.quit()
}

func TestAWasmWorkerStopsListeningWhenItQuits(t *testing.T) {
	w := startWorker(t)
	w.quit()
	if !w.removed.Equal(w.added) {
		t.Fatal("the worker did not remove the listener it added")
	}
	w.send("isready")
	select {
	case p := <-w.posted:
		t.Fatalf("the worker posted %q after quit", p.line)
	case <-time.After(20 * time.Millisecond):
	}
}

func TestAWasmWorkerStopsAnInfiniteSearchWhenAStopMessageArrives(t *testing.T) {
	w := startWorker(t)
	for _, position := range stopPositions {
		w.send(position)
		w.send("go infinite")
		sent := <-w.sendLater("stop", searchFor)
		latency := w.await("bestmove").at.Sub(sent)
		t.Logf("%s: bestmove %v after stop", position, latency)
		if latency > stopWithin {
			t.Errorf("%s: bestmove came %v after stop, want within %v", position, latency, stopWithin)
		}
	}
	w.quit()
}
