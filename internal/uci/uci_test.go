package uci

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func run(t *testing.T, input string) []string {
	t.Helper()
	var out bytes.Buffer
	if err := New(strings.NewReader(input), &out).Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	return strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
}

func TestHandshake(t *testing.T) {
	got := run(t, "uci\nisready\nquit\n")
	if len(got) != 4 {
		t.Fatalf("got %d lines, want 4: %q", len(got), got)
	}
	if !strings.HasPrefix(got[0], "id name Stone ") {
		t.Errorf("line 1 = %q, want prefix %q", got[0], "id name Stone ")
	}
	if !strings.HasPrefix(got[1], "id author ") {
		t.Errorf("line 2 = %q, want prefix %q", got[1], "id author ")
	}
	if got[2] != "uciok" || got[3] != "readyok" {
		t.Errorf("lines 3-4 = %q, want uciok, readyok", got[2:])
	}
}

func TestGoAnswersBestmove(t *testing.T) {
	got := run(t, "position startpos moves e2e4\ngo wtime 1000 btime 1000\nquit\n")
	if len(got) != 1 || !strings.HasPrefix(got[0], "bestmove ") {
		t.Fatalf("got %q, want a single bestmove line", got)
	}
}

func TestIgnoresUnknownAndBlankLines(t *testing.T) {
	got := run(t, "\n   \nxyzzy foo\r\nisready\r\n")
	if len(got) != 1 || got[0] != "readyok" {
		t.Fatalf("got %q, want [readyok]", got)
	}
}

func TestQuitStopsReading(t *testing.T) {
	got := run(t, "quit\nisready\n")
	if len(got) != 1 || got[0] != "" {
		t.Fatalf("got %q, want no output after quit", got)
	}
}

func TestStoresPosition(t *testing.T) {
	e := New(strings.NewReader(""), &bytes.Buffer{})
	e.handle("position startpos moves e2e4 e7e5")
	if want := "startpos moves e2e4 e7e5"; e.position != want {
		t.Fatalf("position = %q, want %q", e.position, want)
	}
	e.handle("ucinewgame")
	if e.position != "" {
		t.Fatalf("position after ucinewgame = %q, want empty", e.position)
	}
}

func TestBenchCommand(t *testing.T) {
	got := run(t, "bench\nquit\n")
	if len(got) != 1 || !regexp.MustCompile(`^\d+ nodes \d+ nps$`).MatchString(got[0]) {
		t.Fatalf("got %q, want one '<n> nodes <n> nps' line", got)
	}
}
