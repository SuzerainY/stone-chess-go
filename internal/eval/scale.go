package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	drawishMargin  = 310
	drawishDivisor = 4
)

func scaleDrawish(p *board.Position, white int) int {
	strong := strongerSide(white)
	if p.Pieces(chess.NewPiece(strong, chess.Pawn)) == 0 &&
		pieceMaterialEG(p, strong)-pieceMaterialEG(p, strong.Other()) <= drawishMargin {
		return white / drawishDivisor
	}
	return white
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
		sum += materialEG[pt] * p.Pieces(chess.NewPiece(c, pt)).Count()
	}
	return sum
}
