package uci

import (
	"errors"
	"regexp"
	"strings"
	"sync"
	"testing"
)

var errClosed = errors.New("closed")

type syncBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *syncBuffer) Len() int {
	return len(b.String())
}

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) {
	return 0, errClosed
}

func run(t *testing.T, input string) []string {
	t.Helper()
	var out strings.Builder
	if err := New(strings.NewReader(input), &out).Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	return strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
}

func TestHandshake(t *testing.T) {
	got := run(t, "uci\nisready\nquit\n")
	want := []*regexp.Regexp{
		regexp.MustCompile(`^id name Stone \S+$`),
		regexp.MustCompile(`^id author .+$`),
		regexp.MustCompile(`^option name Move Overhead type spin default 100 min 0 max 5000$`),
		regexp.MustCompile(`^uciok$`),
		regexp.MustCompile(`^readyok$`),
	}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %d lines", got, len(want))
	}
	for i, re := range want {
		if !re.MatchString(got[i]) {
			t.Errorf("line %d = %q, want match for %s", i+1, got[i], re)
		}
	}
}

func TestGoAnswersBestmoveAfterItsInfoLines(t *testing.T) {
	got := run(t, "position startpos moves e2e4\ngo wtime 1000 btime 1000\n")
	last := len(got) - 1
	if last < 1 || !strings.HasPrefix(got[last], "bestmove ") || !infoLine.MatchString(got[last-1]) {
		t.Fatalf("got %q, want info lines then one bestmove", got)
	}
}

func TestIgnoresUnknownAndBlankLines(t *testing.T) {
	got := run(t, "\n   \nxyzzy foo\r\nisready\r\n")
	if len(got) != 1 || got[0] != "readyok" {
		t.Fatalf("got %q, want [readyok]", got)
	}
}

func TestCommandsAcceptTabsAndRepeatedSpaces(t *testing.T) {
	got := run(t, "\tisready\n  isready \t \nposition\tstartpos  moves\t\te2e4\n\tquit  \nisready\n")
	if len(got) != 2 || got[0] != "readyok" || got[1] != "readyok" {
		t.Fatalf("got %q, want two readyok lines and nothing after quit", got)
	}
}

func TestQuitStopsReading(t *testing.T) {
	if got := run(t, "quit\nisready\n"); len(got) != 1 || got[0] != "" {
		t.Fatalf("got %q, want no output after quit", got)
	}
}

func TestBench(t *testing.T) {
	got := run(t, "bench\n")
	if len(got) != 1 || !regexp.MustCompile(`^\d+ nodes \d+ nps$`).MatchString(got[0]) {
		t.Fatalf("got %q, want one '<n> nodes <n> nps' line", got)
	}
}

func TestWriteErrorStopsTheLoop(t *testing.T) {
	err := New(strings.NewReader("isready\nisready\n"), closedWriter{}).Run()
	if !errors.Is(err, errClosed) {
		t.Fatalf("Run() = %v, want %v", err, errClosed)
	}
}
