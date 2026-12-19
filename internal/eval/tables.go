package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const mirrorRanks chess.Square = 56

var (
	whiteView = [chess.NumColors]chess.Square{chess.White: 0, chess.Black: mirrorRanks}
	whiteSign = [chess.NumColors]int{chess.White: 1, chess.Black: -1}
	tables    = newPieceSquareTables(valuesOf(&weights))
)

type squareValue func(chess.PieceType, chess.Square) (int, int)

func valuesOf(w *Weights) squareValue {
	return w.PieceSquare
}

func (w *Weights) PieceSquare(pt chess.PieceType, sq chess.Square) (int, int) {
	return w[materialMG[pt]] + w[placementWeight(middlegame, pt, sq)],
		w[materialEG[pt]] + w[placementWeight(endgame, pt, sq)]
}

type pieceSquareTables struct {
	mg, eg [chess.NumPieces][chess.NumSquares]int32
	phase  [chess.NumPieces]int
}

type sums struct {
	mg, eg, phase int
}

func newPieceSquareTables(value squareValue) pieceSquareTables {
	var t pieceSquareTables
	for pc := range chess.NoPiece {
		c := pc.Color()
		t.phase[pc] = phaseWeights[pc.Type()]
		for sq := range chess.NoSquare {
			mg, eg := value(pc.Type(), sq^whiteView[c])
			t.mg[pc][sq] = int32(whiteSign[c] * mg)
			t.eg[pc][sq] = int32(whiteSign[c] * eg)
		}
	}
	return t
}

func (t *pieceSquareTables) sum(p *board.Position, from, to chess.Piece) sums {
	var s sums
	for pc := from; pc < to; pc++ {
		b := p.Pieces(pc)
		s.phase += t.phase[pc] * b.Count()
		for b != 0 {
			sq := b.PopLSB()
			s.mg += int(t.mg[pc][sq])
			s.eg += int(t.eg[pc][sq])
		}
	}
	return s
}
