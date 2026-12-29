package eval

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const drawishDivisor = 4

var drawishMargin = largerMinor(&endgameMaterial)

func largerMinor(material *[chess.NumPieceTypes]int) int {
	return max(material[chess.Knight], material[chess.Bishop])
}

func scaleDrawish(p *board.Position, white int) int {
	if drawish(p, white) {
		return white / drawishDivisor
	}
	return white
}

func drawish(p *board.Position, white int) bool {
	strong := strongerSide(white)
	return p.Pieces(chess.NewPiece(strong, chess.Pawn)) == 0 &&
		pieceMaterialEG(p, strong)-pieceMaterialEG(p, strong.Other()) <= drawishMargin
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
