package uciclient

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

const searchStart = "expect position fen 8/8/8/8/8/8/8/K1k5 w - - 0 1\nexpect go nodes 1\n"

var endgame = Position{FEN: "8/8/8/8/8/8/8/K1k5 w - - 0 1"}

func TestStartReadsTheEngineName(t *testing.T) {
	e := newFake(t, handshake+quit)
	if got, want := e.Name(), "Fake Engine 1.0"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
}

func TestStartGivesUpWhenTheEngineNeverSaysUCIOK(t *testing.T) {
	_, err := startFake(shortContext(t), t, "expect uci\nsend id name Slow\nhang\n")
	if !errors.Is(err, ErrNoAnswer) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Start = %v, want ErrNoAnswer wrapping context.DeadlineExceeded", err)
	}
}

func TestStartReportsAProgramThatDoesNotExist(t *testing.T) {
	if _, err := Start(testContext(t), filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("Start of a missing program succeeded")
	}
}

func TestStartReportsAnEngineThatExitsDuringTheHandshake(t *testing.T) {
	_, err := startFake(testContext(t), t, "expect uci\nstderr no licence\nexit\n")
	if !errors.Is(err, ErrExited) || !strings.Contains(err.Error(), "no licence") {
		t.Errorf("Start = %v, want ErrExited with the engine's stderr", err)
	}
}

func TestCloseSendsQuitAndWaitsForTheExit(t *testing.T) {
	e, err := startFake(testContext(t), t, handshake+quit)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := e.Close(testContext(t)); err != nil {
		t.Errorf("Close = %v, want nil", err)
	}
	if err := e.Close(testContext(t)); err != nil {
		t.Errorf("second Close = %v, want nil", err)
	}
}

type exitBeforeWriteReturns struct {
	io.Writer
	exited <-chan struct{}
}

func (w exitBeforeWriteReturns) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	<-w.exited
	return n, err
}

func TestCloseSucceedsWhenTheEngineExitsTheMomentItReadsQuit(t *testing.T) {
	e, err := startFake(testContext(t), t, handshake+quit)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	e.stdin = exitBeforeWriteReturns{Writer: e.stdin, exited: e.exited}
	if err := e.Close(testContext(t)); err != nil {
		t.Errorf("Close = %v, want nil", err)
	}
}

func TestCloseKillsAnEngineThatIgnoresQuit(t *testing.T) {
	e, err := startFake(testContext(t), t, handshake+quit+"hang\n")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := e.Close(shortContext(t)); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("Close = %v, want ErrNoAnswer", err)
	}
	if err := e.Close(testContext(t)); err != nil {
		t.Errorf("second Close = %v, want nil", err)
	}
}

func TestEveryCallAfterCloseReturnsErrClosed(t *testing.T) {
	e, err := startFake(testContext(t), t, handshake+quit)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := e.Close(testContext(t)); err != nil {
		t.Fatalf("Close: %v", err)
	}
	checkClosed(t, e)
}

func checkClosed(t *testing.T, e *Engine) {
	t.Helper()
	ctx := testContext(t)
	if _, err := e.Search(ctx, endgame, Nodes(1)); !errors.Is(err, ErrClosed) {
		t.Errorf("Search = %v, want ErrClosed", err)
	}
	if err := e.SetOption(ctx, "Hash", "1"); !errors.Is(err, ErrClosed) {
		t.Errorf("SetOption = %v, want ErrClosed", err)
	}
	if err := e.NewGame(ctx); !errors.Is(err, ErrClosed) {
		t.Errorf("NewGame = %v, want ErrClosed", err)
	}
}

func TestAnEngineThatExitsMidSearchReportsItsStderrAndStaysClosed(t *testing.T) {
	e := newFake(t, handshake+searchStart+"send info depth 1 score cp 3 pv a1a2\nstderr out of memory\nexit\n")
	_, err := e.Search(testContext(t), endgame, Nodes(1))
	if !errors.Is(err, ErrExited) || !strings.Contains(err.Error(), "out of memory") {
		t.Errorf("Search = %v, want ErrExited with the engine's stderr", err)
	}
	if _, err := e.Search(testContext(t), endgame, Nodes(1)); !errors.Is(err, ErrClosed) || !errors.Is(err, ErrExited) {
		t.Errorf("second Search = %v, want ErrClosed wrapping ErrExited", err)
	}
	checkClosed(t, e)
}

func TestSearchGivesUpWhenNoBestmoveArrives(t *testing.T) {
	e := newFake(t, handshake+searchStart+"hang\n")
	_, err := e.Search(shortContext(t), endgame, Nodes(1))
	if !errors.Is(err, ErrNoAnswer) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Search = %v, want ErrNoAnswer wrapping context.DeadlineExceeded", err)
	}
	checkClosed(t, e)
}

func TestALineLongerThan1MiBIsAProtocolError(t *testing.T) {
	long := "send info string " + strings.Repeat("x", maxLineBytes) + "\n"
	e := newFake(t, handshake+searchStart+long+"hang\n")
	if _, err := e.Search(testContext(t), endgame, Nodes(1)); !errors.Is(err, ErrProtocol) {
		t.Errorf("Search = %v, want ErrProtocol", err)
	}
	checkClosed(t, e)
}

func TestAMalformedInfoLineIsAProtocolError(t *testing.T) {
	e := newFake(t, handshake+searchStart+"send info depth deep\nhang\n")
	if _, err := e.Search(testContext(t), endgame, Nodes(1)); !errors.Is(err, ErrProtocol) {
		t.Errorf("Search = %v, want ErrProtocol", err)
	}
	checkClosed(t, e)
}
