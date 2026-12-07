package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	bishopPairMG = 30
	bishopPairEG = 50
)

func bishopPairs(p *board.Position) (int, int) {
	pairs := 0
	for c := range chess.Color(chess.NumColors) {
		pairs += whiteSign[c] * indicator(onBothColours(p.Pieces(chess.NewPiece(c, chess.Bishop))))
	}
	return bishopPairMG * pairs, bishopPairEG * pairs
}

func onBothColours(b chess.Bitboard) bool {
	return b&chess.DarkSquares != 0 && b&^chess.DarkSquares != 0
}
