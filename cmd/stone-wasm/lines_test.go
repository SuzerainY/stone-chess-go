package main

import (
	"bufio"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/uci"
)

func scanLines(t *testing.T, r io.Reader, n int) []string {
	t.Helper()
	in := bufio.NewScanner(r)
	var got []string
	for len(got) < n && in.Scan() {
		got = append(got, in.Text())
	}
	return got
}

func TestQueuedLinesAreReadInTheOrderTheyArrived(t *testing.T) {
	q := newLineQueue()
	q.push("uci")
	q.push("isready")
	q.push("position startpos moves e2e4")
	want := []string{"uci", "isready", "position startpos moves e2e4"}
	if got := scanLines(t, q, len(want)); !slices.Equal(got, want) {
		t.Fatalf("lines = %q, want %q", got, want)
	}
}

func TestAMessageHoldingSeveralLinesGivesEachLine(t *testing.T) {
	q := newLineQueue()
	q.push("ucinewgame\nisready")
	want := []string{"ucinewgame", "isready"}
	if got := scanLines(t, q, len(want)); !slices.Equal(got, want) {
		t.Fatalf("lines = %q, want %q", got, want)
	}
}

func TestAReadWaitsForALine(t *testing.T) {
	q := newLineQueue()
	read := make(chan []string)
	go func() { read <- scanLines(t, q, 1) }()
	select {
	case got := <-read:
		t.Fatalf("read %q before any line arrived", got)
	case <-time.After(20 * time.Millisecond):
	}
	q.push("stop")
	if got := <-read; !slices.Equal(got, []string{"stop"}) {
		t.Fatalf("lines = %q, want [stop]", got)
	}
}

func TestAShortReadLeavesTheRestQueued(t *testing.T) {
	q := newLineQueue()
	q.push("isready")
	first := make([]byte, 3)
	n, err := q.Read(first)
	if err != nil || string(first[:n]) != "isr" {
		t.Fatalf("Read = %q, %v; want \"isr\", nil", first[:n], err)
	}
	if got := scanLines(t, q, 1); !slices.Equal(got, []string{"eady"}) {
		t.Fatalf("rest = %q, want [eady]", got)
	}
}

func collect() (*lineWriter, *[]string) {
	var posted []string
	return &lineWriter{post: func(line string) { posted = append(posted, line) }}, &posted
}

func TestTheWriterPostsEachLineWithoutItsNewline(t *testing.T) {
	w, posted := collect()
	text := "info depth 1 score cp 20\nbestmove e2e4\n"
	if n, err := io.WriteString(w, text); n != len(text) || err != nil {
		t.Fatalf("Write = %d, %v; want %d, nil", n, err, len(text))
	}
	if want := []string{"info depth 1 score cp 20", "bestmove e2e4"}; !slices.Equal(*posted, want) {
		t.Fatalf("posted %q, want %q", *posted, want)
	}
}

func TestTheWriterHoldsAPartialLineUntilItsNewline(t *testing.T) {
	w, posted := collect()
	for _, part := range []string{"best", "move e2", "e4\nread", "yok\n"} {
		if _, err := io.WriteString(w, part); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"bestmove e2e4", "readyok"}; !slices.Equal(*posted, want) {
		t.Fatalf("posted %q, want %q", *posted, want)
	}
}

func TestTheUCILoopAnswersQueuedLinesThroughTheWriter(t *testing.T) {
	q := newLineQueue()
	w, posted := collect()
	for _, line := range []string{"isready", "position startpos moves e2e4", "go depth 1", "quit"} {
		q.push(line)
	}
	if err := uci.New(q, w).Run(); err != nil {
		t.Fatal(err)
	}
	lines := *posted
	if len(lines) < 2 || lines[0] != "readyok" || !strings.HasPrefix(lines[len(lines)-1], "bestmove ") {
		t.Fatalf("posted %q, want readyok first and a bestmove last", lines)
	}
}
