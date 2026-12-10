package uciclient

import (
	"errors"
	"strings"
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

func TestHasOptionReportsTheAdvertisedOptionsWithoutCase(t *testing.T) {
	e := newFake(t, handshake+quit)
	cases := map[string]bool{"Hash": true, "hash": true, "MOVE OVERHEAD": true, "Threads": false, "": false}
	for name, want := range cases {
		if got := e.HasOption(name); got != want {
			t.Errorf("HasOption(%q) = %v, want %v", name, got, want)
		}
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

func advertising(line string) string {
	return "expect uci\nsend " + line + "\nsend uciok\n"
}

func TestSetOptionSendsAnIntegerWithinTheAdvertisedSpinRange(t *testing.T) {
	cases := []struct {
		name, line, value string
	}{
		{"the minimum", "option name Hash type spin default 16 min 1 max 1024", "1"},
		{"the maximum", "option name Hash type spin default 16 min 1 max 1024", "1024"},
		{"a negative range", "option name Contempt type spin default 0 min -100 max 100", "-100"},
		{"min and max in either order", "option name Hash type spin max 64 min 2 default 16", "64"},
		{"a plus sign", "option name Hash type spin default 16 min 1 max 1024", "+128"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			option, _, _ := strings.Cut(strings.TrimPrefix(c.line, "option name "), " type ")
			want := "expect setoption name " + option + " value " + c.value + "\n"
			e := newFake(t, advertising(c.line)+want+ready+quit)
			if err := e.SetOption(testContext(t), option, c.value); err != nil {
				t.Errorf("SetOption(%q, %q) = %v, want nil", option, c.value, err)
			}
		})
	}
}

func TestSetOptionRefusesASpinValueTheEngineDidNotAdvertiseAndSendsNothing(t *testing.T) {
	cases := []struct {
		name, line, value string
	}{
		{"below the minimum", "option name Hash type spin default 16 min 1 max 1024", "0"},
		{"above the maximum", "option name Hash type spin default 16 min 1 max 1024", "2048"},
		{"a fraction", "option name Hash type spin default 16 min 1 max 1024", "1.5"},
		{"a word", "option name Hash type spin default 16 min 1 max 1024", "big"},
		{"an empty value", "option name Hash type spin default 16 min 1 max 1024", ""},
		{"beyond int64", "option name Hash type spin default 16 min 1 max 1024", "99999999999999999999"},
		{"no min", "option name Hash type spin default 16 max 1024", "16"},
		{"no max", "option name Hash type spin default 16 min 1", "16"},
		{"max as the last word", "option name Hash type spin default 16 min 1 max", "16"},
		{"fractional bounds", "option name Ratio type spin default 0.5 min 0.0 max 1.0", "0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			option, _, _ := strings.Cut(strings.TrimPrefix(c.line, "option name "), " type ")
			e := newFake(t, advertising(c.line)+"expect ucinewgame\n"+ready+quit)
			if err := e.SetOption(testContext(t), option, c.value); !errors.Is(err, ErrOptionValue) {
				t.Errorf("SetOption(%q, %q) = %v, want ErrOptionValue", option, c.value, err)
			}
			if err := e.NewGame(testContext(t)); err != nil {
				t.Errorf("NewGame after a refused value = %v, want nil", err)
			}
		})
	}
}

func TestSetOptionSendsValuesOfOtherOptionTypesAsGiven(t *testing.T) {
	cases := []struct {
		name, line, option, value string
	}{
		{"check", "option name Ponder type check default false", "Ponder", "maybe"},
		{"combo", "option name Style type combo default Normal var Solid var Normal", "Style", "Wild"},
		{"string", "option name Book File type string default <empty>", "Book File", "min max 1"},
		{"button", "option name Clear Hash type button", "Clear Hash", "x"},
		{"a missing type word value", "option name Level type", "Level", "0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := "expect setoption name " + c.option + " value " + c.value + "\n"
			e := newFake(t, advertising(c.line)+want+ready+quit)
			if err := e.SetOption(testContext(t), c.option, c.value); err != nil {
				t.Errorf("SetOption(%q, %q) = %v, want nil", c.option, c.value, err)
			}
		})
	}
}
