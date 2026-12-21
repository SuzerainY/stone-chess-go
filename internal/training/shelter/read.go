package shelter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
)

const BlockLines = 100

var errLine = errors.New("want a FEN, a space and 1-0, 0-1 or 1/2-1/2")

var whiteResults = map[string]float64{"1-0": 1, "0-1": 0, "1/2-1/2": 0.5}

func ParseLine(line string) (board.Position, float64, error) {
	fen, resultText, cut := strings.CutLast(line, " ")
	result, known := whiteResults[resultText]
	if !cut || !known {
		return board.Position{}, 0, fmt.Errorf("%q: %w", line, errLine)
	}
	p, err := board.ParseFEN(fen)
	if err != nil {
		return board.Position{}, 0, fmt.Errorf("%q: %w", line, err)
	}
	return p, result, nil
}

func ReadBlocks(r io.Reader, k float64) ([]Stats, error) {
	lines := bufio.NewScanner(r)
	var blocks []Stats
	for n := 0; lines.Scan(); n++ {
		if n%BlockLines == 0 {
			blocks = append(blocks, Stats{})
		}
		p, result, err := ParseLine(lines.Text())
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
