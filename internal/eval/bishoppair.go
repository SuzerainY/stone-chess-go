package eval

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func bishopPairs(p *board.Position) (int, int) {
	pairs := bishopPairBalance(p)
	return weights[bishopPairMG] * pairs, weights[bishopPairEG] * pairs
}

func bishopPairBalance(p *board.Position) int {
	pairs := 0
	for c := range chess.Color(chess.NumColors) {
		pairs += whiteSign[c] * indicator(onBothColours(p.Pieces(chess.NewPiece(c, chess.Bishop))))
	}
	return pairs
}

func onBothColours(b chess.Bitboard) bool {
	return b&chess.DarkSquares != 0 && b&^chess.DarkSquares != 0
}
