package pawnresiduals

import (
	"bufio"
	"fmt"
	"io"

	"github.com/SuzerainY/stone-chess-go/internal/training/positions"
)

const BlockLines = 100

func ReadBlocks(r io.Reader, k float64) ([]Stats, error) {
	lines := bufio.NewScanner(r)
	var blocks []Stats
	for n := 0; lines.Scan(); n++ {
		if n%BlockLines == 0 {
			blocks = append(blocks, Stats{})
		}
		p, result, err := positions.ParseLabelled(lines.Text())
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
		blocks[len(blocks)-1].AddPosition(&p, result, k)
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("read the positions: %w", err)
	}
	return blocks, nil
}

func Total(blocks []Stats) Stats {
	var total Stats
	for i := range blocks {
		total.Merge(&blocks[i])
	}
	return total
}
