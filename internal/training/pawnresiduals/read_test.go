package pawnresiduals

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/training/positions"
)

const isolatedLine = "3rk3/pp3ppp/8/8/8/8/P1P2PPP/3RK3 w - - 0 30 1/2-1/2\n"

func TestReadBlocksCutsTheLinesIntoBlocksOfAHundred(t *testing.T) {
	const lines = 2*BlockLines + BlockLines/2
	blocks, err := ReadBlocks(strings.NewReader(strings.Repeat(isolatedLine, lines)), testK)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 3 {
		t.Fatalf("%d blocks, want 3", len(blocks))
	}
	for i, n := range []int{BlockLines, BlockLines, BlockLines / 2} {
		if got := blocks[i].Showing[Isolated].Count; got != n {
			t.Errorf("block %d: %d isolated sides, want %d", i, got, n)
		}
	}
	if total := Total(blocks); total.Lines != lines || total.Showing[Isolated].Count != lines {
		t.Errorf("total %d isolated sides in %d lines, want %d in %d", total.Showing[Isolated].Count, total.Lines,
			lines, lines)
	}
}

func TestReadBlocksNamesTheBadLine(t *testing.T) {
	_, err := ReadBlocks(strings.NewReader(isolatedLine+"8/8/8/8/8/8/8/8 w - - 0 1 2-0\n"), testK)
	if !errors.Is(err, positions.ErrNotLabelled) || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err = %v, want line 2 named", err)
	}
}
