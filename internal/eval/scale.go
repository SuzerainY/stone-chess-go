package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const drawishDivisor = 4

func scaleDrawish(p *board.Position, white int) int {
	if drawish(p, white) {
		return white / drawishDivisor
	}
	return white
}

func drawish(p *board.Position, white int) bool {
	strong := strongerSide(white)
	return p.Pieces(chess.NewPiece(strong, chess.Pawn)) == 0 &&
		pieceMaterialEG(p, strong)-pieceMaterialEG(p, strong.Other()) <= endgameMaterial[chess.Bishop]
}

func strongerSide(white int) chess.Color {
	if white < 0 {
		return chess.Black
	}
	return chess.White
}

func pieceMaterialEG(p *board.Position, c chess.Color) int {
	sum := 0
	for pt := chess.Knight; pt < chess.King; pt++ {
		sum += endgameMaterial[pt] * p.Pieces(chess.NewPiece(c, pt)).Count()
	}
	return sum
}
