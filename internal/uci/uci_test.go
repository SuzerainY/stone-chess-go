package uci

import (
	"errors"
	"regexp"
	"strings"
	"testing"
)

var errClosed = errors.New("closed")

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

func TestGoAnswersBestmove(t *testing.T) {
	got := run(t, "position startpos moves e2e4\ngo wtime 1000 btime 1000\n")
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
	if got := run(t, "quit\nisready\n"); len(got) != 1 || got[0] != "" {
		t.Fatalf("got %q, want no output after quit", got)
	}
}

func TestPositionIsStoredNormalizedAndClearedByNewGame(t *testing.T) {
	e := New(strings.NewReader(""), &strings.Builder{})
	e.handle("position  startpos   moves e2e4 e7e5 ")
	if want := "startpos moves e2e4 e7e5"; e.position != want {
		t.Fatalf("position = %q, want %q", e.position, want)
	}
	e.handle("ucinewgame")
	if e.position != "" {
		t.Fatalf("position after ucinewgame = %q, want empty", e.position)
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
