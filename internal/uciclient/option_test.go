package uciclient

import (
	"errors"
	"testing"
)

const ready = "expect isready\nsend info string applied\nsend readyok\n"

func TestSetOptionSendsTheOptionAndWaitsUntilReady(t *testing.T) {
	e := newFake(t, handshake+"expect setoption name Hash value 256\n"+ready+quit)
	if err := e.SetOption(testContext(t), "Hash", "256"); err != nil {
		t.Errorf("SetOption = %v, want nil", err)
	}
}

func TestSetOptionMatchesNamesWithoutCase(t *testing.T) {
	e := newFake(t, handshake+"expect setoption name hash value 1\n"+ready+quit)
	if err := e.SetOption(testContext(t), "hash", "1"); err != nil {
		t.Errorf("SetOption = %v, want nil", err)
	}
}

func TestOptionNamesMayHoldSpaces(t *testing.T) {
	e := newFake(t, handshake+"expect setoption name Move Overhead value 300\n"+ready+quit)
	if err := e.SetOption(testContext(t), "Move Overhead", "300"); err != nil {
		t.Errorf("SetOption = %v, want nil", err)
	}
}

func TestSetOptionRefusesAnUnadvertisedOptionAndSendsNothing(t *testing.T) {
	e := newFake(t, handshake+"expect ucinewgame\n"+ready+quit)
	if err := e.SetOption(testContext(t), "Threads", "1"); !errors.Is(err, ErrUnknownOption) {
		t.Errorf("SetOption = %v, want ErrUnknownOption", err)
	}
	if err := e.NewGame(testContext(t)); err != nil {
		t.Errorf("NewGame after a refused option = %v, want nil", err)
	}
}

func TestNewGameSendsUCINewGameAndWaitsUntilReady(t *testing.T) {
	e := newFake(t, handshake+"expect ucinewgame\n"+ready+quit)
	if err := e.NewGame(testContext(t)); err != nil {
		t.Errorf("NewGame = %v, want nil", err)
	}
}

func TestSetOptionAndNewGameWaitForReadyok(t *testing.T) {
	setOption := newFake(t, handshake+"expect setoption name Hash value 1\nexpect isready\nhang\n")
	if err := setOption.SetOption(shortContext(t), "Hash", "1"); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("SetOption without readyok = %v, want ErrNoAnswer", err)
	}
	newGame := newFake(t, handshake+"expect ucinewgame\nexpect isready\nhang\n")
	if err := newGame.NewGame(shortContext(t)); !errors.Is(err, ErrNoAnswer) {
		t.Errorf("NewGame without readyok = %v, want ErrNoAnswer", err)
	}
}

func TestAnOptionLineWithoutATypeStillNamesTheOption(t *testing.T) {
	untyped := "expect uci\nsend option name Clear Hash\nsend uciok\n"
	e := newFake(t, untyped+"expect setoption name Clear Hash value x\n"+ready+quit)
	if err := e.SetOption(testContext(t), "Clear Hash", "x"); err != nil {
		t.Errorf("SetOption = %v, want nil", err)
	}
}
