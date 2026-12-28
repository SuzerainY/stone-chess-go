package positions

import (
	"errors"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const labelledFEN = "r1bq1rk1/pp2b2p/2n1p3/2ppn1p1/4P3/2PP1N1P/PB1NBPP1/R2Q1RK1 w - - 1 15"

func TestParseLabelledReadsThePositionAndWhitesResult(t *testing.T) {
	for text, want := range map[string]float64{"1-0": 1, "0-1": 0, "1/2-1/2": 0.5} {
		p, result, err := ParseLabelled(labelledFEN + " " + text)
		if err != nil {
			t.Fatalf("%s: %v", text, err)
		}
		if result != want || p.FEN() != labelledFEN {
			t.Errorf("%s: ParseLabelled = %q, %v, want %q, %v", text, p.FEN(), result, labelledFEN, want)
		}
	}
}

func TestParseLabelledReadsTheLinesALabelledPositionWrites(t *testing.T) {
	l := Labelled{FEN: labelledFEN}
	line := l.Line()
	if _, _, err := ParseLabelled(line[:len(line)-1]); err != nil {
		t.Fatalf("%q: %v", line, err)
	}
}

func TestParseLabelledRefusesALineWithoutAResult(t *testing.T) {
	for _, line := range []string{"", labelledFEN, labelledFEN + " 1-1", labelledFEN + " 1-0 ", labelledFEN + "1-0"} {
		if _, _, err := ParseLabelled(line); !errors.Is(err, ErrNotLabelled) {
			t.Errorf("%q: err = %v, want %v", line, err, ErrNotLabelled)
		}
	}
}

func TestParseLabelledRefusesABadFEN(t *testing.T) {
	if _, _, err := ParseLabelled("8/8/8/8/8/8/8/8 w - - 0 1 1-0"); err == nil {
		t.Fatal("a board with no kings was read")
	}
}

func FuzzParseLabelled(f *testing.F) {
	f.Add(labelledFEN + " 1-0")
	f.Add(labelledFEN + " 1/2-1/2")
	f.Add("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1 0-1")
	f.Add(labelledFEN)
	f.Add(" 1-0")
	f.Add("")
	f.Fuzz(func(t *testing.T, line string) {
		p, result, err := ParseLabelled(line)
		if err != nil {
			return
		}
		if result != 0 && result != 0.5 && result != 1 {
			t.Fatalf("%q: result %v", line, result)
		}
		if _, err := board.ParseFEN(p.FEN()); err != nil {
			t.Fatalf("%q: its position's FEN %q does not parse: %v", line, p.FEN(), err)
		}
	})
}
