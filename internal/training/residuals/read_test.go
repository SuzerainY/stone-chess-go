package residuals

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positions"
)

const (
	isolatedLine      = "3rk3/pp3ppp/8/8/8/8/P1P2PPP/3RK3 w - - 0 30 1/2-1/2\n"
	backwardLine      = "3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25 0-1\n"
	doubledLine       = "8/pp3kpp/2p5/8/8/1P6/PP3KPP/8 w - - 0 30 1-0\n"
	rooksLine         = "r4rk1/pp3ppp/2p5/8/8/4P3/PP3PPP/2RR2K1 b - - 0 25 1-0\n"
	rookedTooLateLine = "r5k1/pp3ppp/2p5/8/8/4P3/PP3PPP/2R3K1 w - - 0 25 1/2-1/2\n"
)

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
		if got := blocks[i].Patterns[Isolated].Showing.Count; got != n {
			t.Errorf("block %d: %d isolated sides, want %d", i, got, n)
		}
	}
	if total := Total(blocks); total.Lines != lines || total.Patterns[Isolated].Showing.Count != lines {
		t.Errorf("total %d isolated sides in %d lines, want %d in %d",
			total.Patterns[Isolated].Showing.Count, total.Lines, lines, lines)
	}
}

func TestReadBlocksNamesTheBadLine(t *testing.T) {
	_, err := ReadBlocks(strings.NewReader(isolatedLine+"8/8/8/8/8/8/8/8 w - - 0 1 2-0\n"), testK)
	if !errors.Is(err, positions.ErrNotLabelled) || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err = %v, want line 2 named", err)
	}
}
