package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const mirrorRanks chess.Square = 56

var (
	whiteView = [chess.NumColors]chess.Square{chess.White: 0, chess.Black: mirrorRanks}
	whiteSign = [chess.NumColors]int{chess.White: 1, chess.Black: -1}
)

type squareValue func(chess.PieceType, chess.Square) int

type pieceSquareTables struct {
	mg, eg [chess.NumPieces][chess.NumSquares]int32
}

func newPieceSquareTables(mg, eg squareValue) pieceSquareTables {
	var t pieceSquareTables
	for pc := range chess.NoPiece {
		c, pt := pc.Color(), pc.Type()
		for sq := range chess.NoSquare {
			own := sq ^ whiteView[c]
			t.mg[pc][sq] = int32(whiteSign[c] * mg(pt, own))
			t.eg[pc][sq] = int32(whiteSign[c] * eg(pt, own))
		}
	}
	return t
}

func (t *pieceSquareTables) sum(p *board.Position) (int, int) {
	mg, eg := 0, 0
	for pc := range chess.NoPiece {
		for b := p.Pieces(pc); b != 0; {
			sq := b.PopLSB()
			mg += int(t.mg[pc][sq])
			eg += int(t.eg[pc][sq])
		}
	}
	return mg, eg
}
