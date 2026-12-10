package uci

import (
	"errors"
	"regexp"
	"strings"
	"sync"
	"testing"
)

var (
	errClosed  = errors.New("closed")
	nodesField = regexp.MustCompile(` nodes (\d+) `)
)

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
		regexp.MustCompile(`^option name Hash type spin default 16 min 1 max 32768$`),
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

func TestWriteErrorStopsTheLoop(t *testing.T) {
	err := New(strings.NewReader("isready\nisready\n"), closedWriter{}).Run()
	if !errors.Is(err, errClosed) {
		t.Fatalf("Run() = %v, want %v", err, errClosed)
	}
}

func lastNodes(t *testing.T, lines []string) string {
	t.Helper()
	info := lines[len(lines)-2]
	match := nodesField.FindStringSubmatch(info)
	if match == nil {
		t.Fatalf("output %q ends without an info line before its bestmove", lines)
	}
	return match[1]
}

func searchToDepthFour(e engineOutput) []string {
	const kiwipete = "position fen r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"
	e.handle(kiwipete)
	e.handle("go depth 4")
	return e.await()
}

func TestUcinewgameMakesTheNextSearchMatchAFreshEngine(t *testing.T) {
	fresh := searchToDepthFour(newEngine())
	e := newEngine()
	searchToDepthFour(e)
	e.out.buf.Reset()
	kept := searchToDepthFour(e)
	e.handle("ucinewgame")
	e.out.buf.Reset()
	cleared := searchToDepthFour(e)
	if len(fresh) != 5 || len(cleared) != 5 || lastNodes(t, cleared) != lastNodes(t, fresh) {
		t.Fatalf("after ucinewgame the search gives %q, want four depths as a fresh engine gives %q", cleared, fresh)
	}
	if lastNodes(t, kept) == lastNodes(t, fresh) {
		t.Fatalf("a second search without ucinewgame counts %s nodes like a fresh engine; the table was lost",
			lastNodes(t, kept))
	}
}
