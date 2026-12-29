package selfplay

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const testStartsHead = "games-header-sha256 " + "abababababababababababababababababababababababababababababababab" +
	"\nscore the run's recorded 20000-node search\ndraw-seed 1\nper-pool 7500\n"

var testStartsText = testStartsHead + "O 12 4 35 e2e4 e7e5 g1f3 b8c6\nS 40 3 -7 d2d4 d7d5 c2c4\nO 7 0 0\n"

func movesText(s Start) string {
	words := make([]string, len(s))
	for i, m := range s {
		words[i] = m.String()
	}
	return strings.Join(words, " ")
}

func TestAStartsFileReadsAsItsStartsMovesInOrder(t *testing.T) {
	starts, err := ParseStarts(testStartsText)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"e2e4 e7e5 g1f3 b8c6", "d2d4 d7d5 c2c4", ""}
	if len(starts) != len(want) {
		t.Fatalf("%d starts, want %d", len(starts), len(want))
	}
	for i, s := range starts {
		if got := movesText(s); got != want[i] {
			t.Errorf("start %d: %q, want %q", i, got, want[i])
		}
	}
}

func TestParseStartsRefusesAnythingButAStartsFile(t *testing.T) {
	cases := map[string]string{
		"no head":            strings.SplitN(testStartsText, "\n", 2)[1],
		"another score":      strings.Replace(testStartsText, "recorded", "fresh", 1),
		"an unwritten space": strings.Replace(testStartsText, "draw-seed ", "draw-seed  ", 1),
		"no last newline":    strings.TrimSuffix(testStartsText, "\n"),
		"no starts":          testStartsHead,
	}
	for _, line := range []string{
		"", "O 1 0", "X 1 0 0", "OS 1 0 0", "O -1 0 0", "O 1 x 0", "O 1 0 x", "O 1 2 0 e2e4", "O 1 1 0 e2e5",
	} {
		cases["the start "+line] = testStartsHead + line + "\n"
	}
	for name, text := range cases {
		if starts, err := ParseStarts(text); !errors.Is(err, ErrStartsFile) {
			t.Errorf("%s: read as %v, %v", name, starts, err)
		}
	}
}

func FuzzParseStarts(f *testing.F) {
	f.Add(testStartsText)
	f.Add(testStartsHead + "S 7 0 -200\n")
	f.Fuzz(func(t *testing.T, text string) {
		starts, err := ParseStarts(text)
		if err != nil {
			return
		}
		if want := strings.Count(text, "\n") - startsHeadLines; len(starts) != want {
			t.Fatalf("%q read as %d starts, want one a line, %d", text, len(starts), want)
		}
		for _, s := range starts {
			p := board.StartPosition()
			for _, m := range s {
				var legal board.MoveList
				p.GenerateLegal(&legal)
				if !slices.Contains(legal.Moves(), m) {
					t.Fatalf("%q read a start with the illegal move %v", text, m)
				}
				p.Make(m)
			}
		}
	})
}
