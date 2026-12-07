package uci

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestMoveOverheadIsSetInMilliseconds(t *testing.T) {
	tests := []struct {
		args string
		want time.Duration
	}{
		{"name Move Overhead value 200", 200 * time.Millisecond},
		{"name move overhead value 0", 0},
		{"name MOVE OVERHEAD value 5000", 5 * time.Second},
	}
	for _, tt := range tests {
		if got, err := parseOverhead(strings.Fields(tt.args)); err != nil || got != tt.want {
			t.Errorf("setoption %s = %v, %v, want %v", tt.args, got, err, tt.want)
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
		{"name Hash value 16", errOptionName},
		{"name MoveOverhead value 10", errOptionName},
		{"name Move Overhead value 5001", errOverhead},
		{"name Move Overhead value -1", errOverhead},
		{"name Move Overhead value 1.5", errOverhead},
	}
	for _, tt := range tests {
		if _, err := parseOverhead(strings.Fields(tt.args)); !errors.Is(err, tt.want) {
			t.Errorf("setoption %s = %v, want %v", tt.args, err, tt.want)
		}
	}
}

func TestSetOptionChangesTheOverheadOrKeepsItWithOneInfoString(t *testing.T) {
	e := newEngine()
	if e.overhead != defaultOverhead {
		t.Fatalf("default overhead %v, want %v", e.overhead, defaultOverhead)
	}
	e.handle("setoption name Move Overhead value 250")
	e.handle("setoption name Move Overhead value 9999")
	got := e.lines()
	rejected := len(got) == 1 && strings.HasPrefix(got[0], "info string setoption rejected: ")
	if e.overhead != 250*time.Millisecond || !rejected {
		t.Fatalf("overhead %v with output %q, want 250ms and one rejection", e.overhead, got)
	}
}

func FuzzSetOption(f *testing.F) {
	for _, s := range []string{"name Move Overhead value 30", "name Move Overhead value -7", "name x value", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, args string) {
		e := newEngine()
		e.handle("setoption " + args)
		if e.overhead < 0 || e.overhead > maxOverheadMs*time.Millisecond {
			t.Fatalf("setoption %q set the overhead to %v", args, e.overhead)
		}
		got := e.lines()
		if e.out.Len() != 0 && (len(got) != 1 || !strings.HasPrefix(got[0], "info string setoption")) {
			t.Fatalf("setoption %q answered %q", args, got)
		}
	})
}
