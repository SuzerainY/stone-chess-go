package nnue

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	opponentInputs = 384
	typeInputs     = 64
	blackMirror    = 56
)

var features = newFeatures()

func newFeatures() [chess.NumColors][chess.NoPiece + 1][chess.NoSquare + 1]uint16 {
	var f [chess.NumColors][chess.NoPiece + 1][chess.NoSquare + 1]uint16
	mirror := [chess.NumColors]chess.Square{chess.White: 0, chess.Black: blackMirror}
	for perspective := range chess.Color(chess.NumColors) {
		for pc := range chess.Piece(chess.NumPieces) {
			base := opponentInputs*int(pc.Color()^perspective) + typeInputs*int(pc.Type())
			for sq := range chess.Square(chess.NumSquares) {
				f[perspective][pc][sq] = uint16(base + int(sq^mirror[perspective]))
			}
		}
	}
	return f
}
