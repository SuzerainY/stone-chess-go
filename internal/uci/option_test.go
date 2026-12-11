package uci

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/search"
)

func TestSetOptionParsesEachOptionWithinItsRange(t *testing.T) {
	tests := []struct {
		args   string
		option *spinOption
		want   int
	}{
		{"name Move Overhead value 200", &overheadOption, 200},
		{"name move overhead value 0", &overheadOption, 0},
		{"name MOVE OVERHEAD value 5000", &overheadOption, 5000},
		{"name Hash value 1", &hashOption, 1},
		{"name hash value 256", &hashOption, 256},
		{"name HASH value 32768", &hashOption, search.MaxHashMB},
	}
	for _, tt := range tests {
		if o, got, err := parseSetOption(strings.Fields(tt.args)); err != nil || o != tt.option || got != tt.want {
			t.Errorf("setoption %s = %s %d, %v, want %s %d", tt.args, o.name, got, err, tt.option.name, tt.want)
		}
	}
}

func TestBadSetOptionIsRejected(t *testing.T) {
	tests := []struct {
		args string
		want error
	}{
		{"", errSetOption},
		{"name Move Overhead", errSetOption},
		{"name Move Overhead value", errSetOption},
		{"name value 10", errSetOption},
		{"value 10 name Move Overhead", errSetOption},
		{"name Move Overhead value 10 20", errSetOption},
		{"name Threads value 1", errOptionName},
		{"name MoveOverhead value 10", errOptionName},
		{"name Move Overhead value 5001", errOptionValue},
		{"name Move Overhead value -1", errOptionValue},
		{"name Move Overhead value 1.5", errOptionValue},
		{"name Hash value 0", errOptionValue},
		{"name Hash value 32769", errOptionValue},
		{"name Hash value 99999999999999999999", errOptionValue},
	}
	for _, tt := range tests {
		if _, _, err := parseSetOption(strings.Fields(tt.args)); !errors.Is(err, tt.want) {
			t.Errorf("setoption %s = %v, want %v", tt.args, err, tt.want)
		}
	}
}

func TestEngineStartsAtTheOptionDefaults(t *testing.T) {
	e := newEngine()
	if e.hashMB != search.DefaultHashMB || e.overhead != 100*time.Millisecond {
		t.Fatalf("hash %d MB and overhead %v, want %d MB and 100ms", e.hashMB, e.overhead, search.DefaultHashMB)
	}
}

func TestSetOptionChangesTheOptionOrKeepsItWithOneInfoString(t *testing.T) {
	e := newEngine()
	for _, command := range []string{
		"setoption name Move Overhead value 250",
		"setoption name Hash value 2",
		"setoption name Move Overhead value 9999",
		"setoption name Hash value 0",
	} {
		e.handle(command)
	}
	got := e.lines()
	rejected := len(got) == 2 && !slices.ContainsFunc(got, func(line string) bool {
		return !strings.HasPrefix(line, "info string setoption rejected: ")
	})
	if e.overhead != 250*time.Millisecond || e.hashMB != 2 || !rejected {
		t.Fatalf("overhead %v and hash %d MB with output %q, want 250ms, 2 MB and two rejections",
			e.overhead, e.hashMB, got)
	}
}

type readyWatcher struct {
	engine      *Engine
	hashAtReady []int
}

func (w *readyWatcher) Write(p []byte) (int, error) {
	if strings.Contains(string(p), "readyok") {
		w.hashAtReady = append(w.hashAtReady, w.engine.searcher.HashMB())
	}
	return len(p), nil
}

func TestIsReadyIsAnsweredAfterSetOptionHasMadeTheNewTable(t *testing.T) {
	const mb = 3
	w := &readyWatcher{}
	w.engine = New(strings.NewReader("setoption name Hash value 3\nisready\nquit\n"), w)
	if err := w.engine.Run(); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	if !slices.Equal(w.hashAtReady, []int{mb}) {
		t.Fatalf("the table held %v MB when readyok was sent, want [%d]", w.hashAtReady, mb)
	}
}

func FuzzSetOption(f *testing.F) {
	for _, s := range []string{"name Move Overhead value 30", "name Hash value 64", "name x value", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, args string) {
		o, value, err := parseSetOption(strings.Fields(args))
		if err == nil && (!slices.Contains(spinOptions[:], o) || value < o.lowest || value > o.highest) {
			t.Fatalf("setoption %q accepted %d for %+v", args, value, o)
		}
	})
}
