package shelter

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
)

const sheltered = "r1bq1rk1/pp2b2p/2n1p3/2ppn1p1/4P3/2PP1N1P/PB1NBPP1/R2Q1RK1 w - - 1 15"

func TestParseLineReadsThePositionAndWhitesResult(t *testing.T) {
	for text, want := range map[string]float64{"1-0": 1, "0-1": 0, "1/2-1/2": 0.5} {
		p, result, err := ParseLine(sheltered + " " + text)
		if err != nil {
			t.Fatalf("%s: %v", text, err)
		}
		if result != want || p.FEN() != sheltered {
			t.Errorf("%s: ParseLine = %q, %v, want %q, %v", text, p.FEN(), result, sheltered, want)
		}
	}
}

func TestParseLineRefusesALineWithoutAResult(t *testing.T) {
	for _, line := range []string{"", sheltered, sheltered + " 1-1", sheltered + " 1-0 ", sheltered + "1-0"} {
		if _, _, err := ParseLine(line); !errors.Is(err, errLine) {
			t.Errorf("%q: err = %v, want %v", line, err, errLine)
		}
	}
}

func TestParseLineRefusesABadFEN(t *testing.T) {
	if _, _, err := ParseLine("8/8/8/8/8/8/8/8 w - - 0 1 1-0"); err == nil {
		t.Fatal("a board with no kings was read")
	}
}

func FuzzParseLine(f *testing.F) {
	f.Add(sheltered + " 1-0")
	f.Add(sheltered + " 1/2-1/2")
	f.Add("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1 0-1")
	f.Add(sheltered)
	f.Add(" 1-0")
	f.Add("")
	f.Fuzz(func(t *testing.T, line string) {
		p, result, err := ParseLine(line)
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

func TestReadBlocksCutsTheLinesIntoBlocksOfAHundred(t *testing.T) {
	const lines = 2*BlockLines + BlockLines/2
	blocks, err := ReadBlocks(strings.NewReader(strings.Repeat(sheltered+" 1-0\n", lines)), testK)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 3 {
		t.Fatalf("%d blocks, want 3", len(blocks))
	}
	for i, n := range []int{BlockLines, BlockLines, BlockLines / 2} {
		if got, want := blocks[i].Population.Count, 2*n; got != want {
			t.Errorf("block %d: %d sides in the population, want %d, both kings castled short", i, got, want)
		}
	}
	total := Total(blocks)
	if total.Population.Count != 2*lines || total.Lines != lines {
		t.Errorf("total population %d in %d lines, want %d in %d", total.Population.Count, total.Lines, 2*lines, lines)
	}
}

func TestReadBlocksNamesTheBadLine(t *testing.T) {
	_, err := ReadBlocks(strings.NewReader(sheltered+" 1-0\n"+sheltered+" 2-0\n"), testK)
	if !errors.Is(err, errLine) || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err = %v, want line 2 named", err)
	}
}
