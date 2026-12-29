package endgamestarts

import (
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	MaxStarts   = 10_000
	emptyBoard  = "......../......../......../......../......../......../......../........"
	rankStride  = chess.NumFiles + len("/")
	randomBits  = 64
	squareBits  = 6
	squareShift = randomBits - squareBits
	clocks      = " - - 0 1"
)

var emptyRuns = strings.NewReplacer(
	"........", "8", ".......", "7", "......", "6", ".....", "5",
	"....", "4", "...", "3", "..", "2", ".", "1",
)

func Generate(seed uint64, n int, piece chess.PieceType) []string {
	rng := chess.SplitMix(seed)
	starts := make([]string, 0, n)
	seen := make(map[string]bool, n)
	for len(starts) < n {
		strong := chess.Color(len(starts) % chess.NumColors)
		if fen, legal := legalFEN(randomFEN(&rng, strong, piece)); legal && !seen[fen] {
			seen[fen] = true
			starts = append(starts, fen)
		}
	}
	return starts
}

func legalFEN(fen string) (string, bool) {
	p, err := board.ParseFEN(fen)
	if err != nil {
		return "", false
	}
	return p.FEN(), true
}

func randomFEN(rng *chess.SplitMix, strong chess.Color, piece chess.PieceType) string {
	grid := []byte(emptyBoard)
	men := [...]chess.Piece{
		chess.NewPiece(strong, chess.King),
		chess.NewPiece(strong.Other(), chess.King),
		chess.NewPiece(strong, piece),
	}
	for _, man := range men {
		grid[gridIndex(randomSquare(rng))] = man.String()[0]
	}
	return emptyRuns.Replace(string(grid)) + " " + strong.String() + clocks
}

func randomSquare(rng *chess.SplitMix) chess.Square {
	return chess.Square(rng.Next() >> squareShift)
}

func gridIndex(sq chess.Square) int {
	return int(chess.Rank8-sq.Rank())*rankStride + int(sq.File())
}
