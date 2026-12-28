package shelter

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positions"
)

const sheltered = "r1bq1rk1/pp2b2p/2n1p3/2ppn1p1/4P3/2PP1N1P/PB1NBPP1/R2Q1RK1 w - - 1 15"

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
	if !errors.Is(err, positions.ErrNotLabelled) || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err = %v, want line 2 named", err)
	}
}
