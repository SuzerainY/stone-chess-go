package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/endgamestarts"
)

var errClosed = errors.New("closed")

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) {
	return 0, errClosed
}

func TestRunWritesOneStartPerLine(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"-ending", "kqk", "-n", "4", "-seed", "9"}, &out); err != nil {
		t.Fatal(err)
	}
	want := endgamestarts.Generate(9, 4, chess.Queen)
	if got := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n"); !slices.Equal(got, want) {
		t.Fatalf("wrote %q, want %q", got, want)
	}
}

func TestDefaultsAreFiftyStartsFromSeedOne(t *testing.T) {
	r, err := parseRequest([]string{"-ending", "krk"})
	if want := (request{seed: 1, n: 50, piece: chess.Rook}); err != nil || r != want {
		t.Fatalf("parseRequest = %+v, %v, want %+v", r, err, want)
	}
}

func TestBadRequestsAreRejected(t *testing.T) {
	tests := []struct {
		args []string
		want error
	}{
		{nil, errEnding},
		{[]string{"-ending", "kbk"}, errEnding},
		{[]string{"-ending", "KRK"}, errEnding},
		{[]string{"-ending", "krk", "-n", "0"}, errCount},
		{[]string{"-ending", "krk", "-n", "10001"}, errCount},
		{[]string{"-ending", "krk", "extra"}, errArguments},
	}
	for _, tt := range tests {
		if _, err := parseRequest(tt.args); !errors.Is(err, tt.want) {
			t.Errorf("parseRequest(%q) = %v, want %v", tt.args, err, tt.want)
		}
	}
}

func TestMalformedFlagsAreRejected(t *testing.T) {
	for _, args := range [][]string{{"-n", "x"}, {"-seed", "-1"}, {"-depth", "3"}} {
		if _, err := parseRequest(args); err == nil {
			t.Errorf("parseRequest(%q) accepted, want an error", args)
		}
	}
}

func TestLargestCountIsAccepted(t *testing.T) {
	r, err := parseRequest([]string{"-ending", "kqk", "-n", "10000"})
	if err != nil || r.n != endgamestarts.MaxStarts {
		t.Fatalf("parseRequest = %+v, %v, want %d starts", r, err, endgamestarts.MaxStarts)
	}
}

func TestRunReturnsTheWriteError(t *testing.T) {
	if err := run([]string{"-ending", "krk", "-n", "1"}, closedWriter{}); !errors.Is(err, errClosed) {
		t.Fatalf("run = %v, want %v", err, errClosed)
	}
}

func TestRunReturnsTheRequestError(t *testing.T) {
	if err := run(nil, &strings.Builder{}); !errors.Is(err, errEnding) {
		t.Fatalf("run = %v, want %v", err, errEnding)
	}
}
