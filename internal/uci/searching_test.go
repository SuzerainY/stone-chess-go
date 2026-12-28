package uci

import (
	"bytes"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const (
	bareKingsFEN       = "k7/8/8/8/8/8/8/K7 w - - 0 1"
	mateInOneFEN       = "6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1"
	matedInOneFEN      = "k7/8/1K6/8/8/8/8/7R b - - 0 1"
	checkmatedFEN      = "k6R/8/1K6/8/8/8/8/8 b - - 0 1"
	eventWait          = 10 * time.Second
	pollInterval       = time.Millisecond
	earlyBestmoveWatch = 100 * time.Millisecond
	stopAttempts       = 50
)

var infoLine = regexp.MustCompile(
	`^info depth \d+ score (cp|mate) -?\d+ nodes \d+ nps \d+ time \d+( pv( [a-h][1-8][a-h][1-8][nbrq]?)+)?$`)

func (e engineOutput) await() []string {
	if e.running != nil {
		<-e.running.done
	}
	e.finishSearch()
	return e.lines()
}

func bestmoveOf(t *testing.T, lines []string) string {
	t.Helper()
	last := lines[len(lines)-1]
	move, ok := strings.CutPrefix(last, "bestmove ")
	if !ok || slices.ContainsFunc(lines[:len(lines)-1], func(l string) bool { return !infoLine.MatchString(l) }) {
		t.Fatalf("output %q, want info lines then one bestmove", lines)
	}
	return move
}

func legalTexts(t *testing.T, fen string) []string {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	var list board.MoveList
	p.GenerateLegal(&list)
	texts := make([]string, 0, list.Len())
	for _, m := range list.Moves() {
		texts = append(texts, m.String())
	}
	return texts
}

func TestGoDepthSendsOneInfoLinePerDepthThenALegalMove(t *testing.T) {
	e := newEngine()
	e.handle("go depth 4")
	got := e.await()
	if len(got) != 5 || !slices.Contains(legalTexts(t, startFEN), bestmoveOf(t, got)) {
		t.Fatalf("output %q, want 4 info lines and a legal bestmove", got)
	}
	for i, line := range got[:4] {
		if !strings.HasPrefix(line, "info depth "+string(rune('1'+i))+" ") {
			t.Errorf("line %d = %q, want depth %d", i+1, line, i+1)
		}
	}
}

func TestInfoScoresMatesInMoves(t *testing.T) {
	tests := []struct {
		fen, depth, score string
	}{
		{mateInOneFEN, "1", "score mate 1 "},
		{matedInOneFEN, "2", "score mate -1 "},
		{checkmatedFEN, "1", "score mate 0 "},
		{bareKingsFEN, "1", "score cp 0 "},
	}
	for _, tt := range tests {
		e := newEngine()
		e.handle("position fen " + tt.fen)
		e.handle("go depth " + tt.depth)
		if got := e.await(); !strings.Contains(got[len(got)-2], tt.score) {
			t.Errorf("%s: last info %q, want %q", tt.fen, got[len(got)-2], tt.score)
		}
	}
}

func TestNullMoveOnlyWithoutALegalMove(t *testing.T) {
	for fen, want := range map[string]string{checkmatedFEN: nullMove, matedInOneFEN: "a8b8"} {
		e := newEngine()
		e.handle("position fen " + fen)
		e.handle("go depth 3")
		if got := bestmoveOf(t, e.await()); got != want {
			t.Errorf("%s: bestmove %s, want %s", fen, got, want)
		}
	}
}

func TestIsReadyIsAnsweredDuringASearch(t *testing.T) {
	e := newEngine()
	e.handle("go infinite")
	e.handle("isready")
	e.handle("stop")
	got := e.await()
	if ready := slices.Index(got, "readyok"); ready < 0 || ready > len(got)-2 {
		t.Fatalf("output %q, want readyok before the bestmove", got)
	}
}

func TestInfiniteSendsBestmoveOnlyAfterStop(t *testing.T) {
	e := newEngine()
	e.handle("position fen " + bareKingsFEN)
	e.handle("go infinite")
	awaitOutput(t, e, "info depth 128 ")
	select {
	case <-e.running.done:
		t.Fatalf("before stop the output is %q, want no bestmove", e.out.String())
	case <-time.After(earlyBestmoveWatch):
	}
	e.handle("stop")
	bestmoveOf(t, e.await())
}

func TestUntimedGoWithoutInfiniteMovesWhenTheDepthEnds(t *testing.T) {
	e := newEngine()
	e.handle("position fen " + bareKingsFEN)
	e.handle("go")
	awaitClosed(t, e.running.done, "no bestmove without stop")
	got := e.await()
	bestmoveOf(t, got)
	if !strings.HasPrefix(got[len(got)-2], "info depth 128 ") {
		t.Fatalf("output %q, want the bestmove once depth 128 completes", got)
	}
}

func TestStopEndsASearchWithABestmove(t *testing.T) {
	e := newEngine()
	e.handle("go depth 128")
	run := e.running
	awaitOutput(t, e, "info depth 1 ")
	e.handle("stop")
	awaitClosed(t, run.done, "stop did not end the search")
	if move := bestmoveOf(t, e.await()); !slices.Contains(legalTexts(t, startFEN), move) {
		t.Fatalf("bestmove %s is not legal", move)
	}
}

func TestStopRightAfterGoIsNeverLost(t *testing.T) {
	for range stopAttempts {
		e := newEngine()
		e.handle("go depth 128")
		e.handle("stop")
		bestmoveOf(t, e.await())
	}
}

func TestStopAfterTheSearchEndsDoesNotReachTheNextSearch(t *testing.T) {
	e := newEngine()
	e.handle("go depth 1")
	<-e.running.done
	e.handle("stop")
	e.handle("go depth 3")
	if got := e.await(); len(got) != 6 || !strings.HasPrefix(got[4], "info depth 3 ") {
		t.Fatalf("output %q, want the second search to reach depth 3", got)
	}
}

func TestCommandsDuringASearchStopItFirst(t *testing.T) {
	e := newEngine()
	e.handle("go infinite")
	e.handle("position startpos moves e2e4")
	e.handle("go depth 1")
	got := e.await()
	moves := slices.DeleteFunc(slices.Clone(got), func(l string) bool { return !strings.HasPrefix(l, "bestmove ") })
	after := "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1"
	if len(moves) != 2 || !slices.Contains(legalTexts(t, after), strings.TrimPrefix(moves[1], "bestmove ")) {
		t.Fatalf("output %q, want two bestmoves, the second for Black after e2e4", got)
	}
}

func TestPositionWaitsForTheSearchOfThePreviousPosition(t *testing.T) {
	e := newEngine()
	e.handle("go infinite")
	e.handle("position startpos moves e2e4")
	got := e.lines()
	if e.running != nil || len(got) == 0 || !slices.Contains(legalTexts(t, startFEN), bestmoveOf(t, got)) {
		t.Fatalf("output %q after position, want the search ended with a bestmove for White", got)
	}
}

func TestQuitDuringASearchEndsItWithABestmove(t *testing.T) {
	var out syncBuffer
	if err := New(strings.NewReader("go infinite\nquit\nisready\n"), &out).Run(); err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if !strings.HasPrefix(got[len(got)-1], "bestmove ") {
		t.Fatalf("output %q, want the stopped search's bestmove last", got)
	}
}

func TestEndOfInputStopsTheSearch(t *testing.T) {
	var out syncBuffer
	if err := New(strings.NewReader("go infinite\n"), &out).Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "bestmove ") {
		t.Fatalf("output %q, want a bestmove", out.String())
	}
}

func TestRejectedGoSendsOneInfoStringAndNoSearch(t *testing.T) {
	e := newEngine()
	e.handle("go depth x")
	if got := e.await(); len(got) != 1 || !strings.HasPrefix(got[0], "info string go rejected: ") || e.running != nil {
		t.Fatalf("output %q, want one rejection and no search", got)
	}
}

type steppedClock struct {
	base  time.Time
	calls atomic.Int64
	later time.Duration
}

func (c *steppedClock) now() time.Time {
	if c.calls.Add(1) == 1 {
		return c.base
	}
	return c.base.Add(c.later)
}

func searchWithClock(t *testing.T, later time.Duration, commands ...string) []string {
	t.Helper()
	var out syncBuffer
	c := &steppedClock{base: time.Unix(0, 0), later: later}
	e := engineOutput{newEngineWithClock(strings.NewReader(""), &out, c.now), &out}
	for _, command := range commands {
		e.handle(command)
	}
	return e.await()
}

func TestElapsedTimeCountsFromTheArrivalOfGo(t *testing.T) {
	if got := searchWithClock(t, 10*time.Second, "go movetime 5000 depth 3"); len(got) != 2 {
		t.Fatalf("output %q, want one depth: 10 s have passed since go of a 4.9 s budget", got)
	}
}

func TestMoveOverheadShortensTheBudget(t *testing.T) {
	const later = 40 * time.Millisecond
	got := searchWithClock(t, later, "setoption name Move Overhead value 0", "go movetime 150 depth 3")
	if len(got) != 4 {
		t.Fatalf("without overhead the output is %q, want three depths", got)
	}
	if got := searchWithClock(t, later, "go movetime 150 depth 3"); len(got) != 2 {
		t.Fatalf("with the default overhead the output is %q, want one depth", got)
	}
}

type exitProbe struct {
	syncBuffer

	bestmove       chan struct{}
	sent           atomic.Bool
	lateClockReads atomic.Int64
}

func newExitProbe() *exitProbe {
	return &exitProbe{bestmove: make(chan struct{})}
}

func (p *exitProbe) Write(b []byte) (int, error) {
	n, err := p.syncBuffer.Write(b)
	if bytes.HasPrefix(b, []byte("bestmove ")) && !p.sent.Swap(true) {
		close(p.bestmove)
	}
	return n, err
}

func (p *exitProbe) now() time.Time {
	if p.sent.Load() {
		p.lateClockReads.Add(1)
	}
	return time.Now()
}

func awaitClosed(t *testing.T, ch <-chan struct{}, failure string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(eventWait):
		t.Fatalf("%s within %v", failure, eventWait)
	}
}

func awaitOutput(t *testing.T, e engineOutput, want string) {
	t.Helper()
	awaitOutputFrom(t, e, 0, want)
}

func awaitOutputFrom(t *testing.T, e engineOutput, start int, want string) {
	t.Helper()
	deadline := time.Now().Add(eventWait)
	for !strings.Contains(e.out.String()[start:], want) {
		if time.Now().After(deadline) {
			t.Fatalf("output %q, want %q within %v", e.out.String(), want, eventWait)
		}
		time.Sleep(pollInterval)
	}
}

func awaitGoroutines(t *testing.T, label string, idle int) {
	t.Helper()
	deadline := time.Now().Add(eventWait)
	for runtime.NumGoroutine() > idle {
		if time.Now().After(deadline) {
			t.Fatalf("%s: %d goroutines %v after the bestmove, want the %d from before go", label,
				runtime.NumGoroutine(), eventWait, idle)
		}
		time.Sleep(pollInterval)
	}
}

func TestTheSearchEndsBeforeItsBestmoveAndItsGoroutineRightAfter(t *testing.T) {
	cases := []struct {
		label    string
		commands []string
	}{
		{"movetime", []string{"go movetime 250"}},
		{"clock", []string{"go wtime 6000 btime 6000 winc 60 binc 60"}},
		{"infinite until stop", []string{"go infinite", "stop"}},
	}
	for _, c := range cases {
		probe := newExitProbe()
		e := newEngineWithClock(strings.NewReader(""), probe, probe.now)
		idle := runtime.NumGoroutine()
		e.handle(c.commands[0])
		run := e.running
		for _, command := range c.commands[1:] {
			e.handle(command)
		}
		awaitClosed(t, probe.bestmove, c.label+": no bestmove")
		awaitClosed(t, run.done, c.label+": the search goroutine did not end")
		awaitGoroutines(t, c.label, idle)
		if n := probe.lateClockReads.Load(); n != 0 {
			t.Fatalf("%s: the search read the clock %d times after its bestmove", c.label, n)
		}
		bestmoveOf(t, strings.Split(strings.TrimSuffix(probe.String(), "\n"), "\n"))
	}
}

func FuzzGoCommand(f *testing.F) {
	seeds := []string{"", "infinite", "depth 2", "wtime 100 btime 100", "movetime 1", "nodes 10", "depth x", "ponder"}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, args string) {
		if strings.Contains(args, perftToken) {
			return
		}
		e := newEngine()
		e.handle("go " + args)
		e.handle("stop")
		got := e.await()
		if len(got) == 1 && strings.HasPrefix(got[0], "info string go rejected: ") {
			return
		}
		if move := bestmoveOf(t, got); !slices.Contains(legalTexts(t, startFEN), move) {
			t.Fatalf("go %q answered %s, not a legal move", args, move)
		}
	})
}
