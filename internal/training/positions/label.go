package positions

import (
	"errors"
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

var (
	ErrNotLabelled = errors.New("want a FEN, a space and 1-0, 0-1 or 1/2-1/2")
	whiteResults   = map[string]float64{"1-0": 1, "0-1": 0, "1/2-1/2": 0.5}
)

func ParseLabelled(line string) (board.Position, float64, error) {
	fen, resultText, cut := strings.CutLast(line, " ")
	result, known := whiteResults[resultText]
	if !cut || !known {
		return board.Position{}, 0, fmt.Errorf("%q: %w", line, ErrNotLabelled)
	}
	p, err := board.ParseFEN(fen)
	if err != nil {
		return board.Position{}, 0, fmt.Errorf("%q: %w", line, err)
	}
	return p, result, nil
}
