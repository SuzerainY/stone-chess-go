package eval

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const mirrorRanks chess.Square = 56

var (
	whiteView = [chess.NumColors]chess.Square{chess.White: 0, chess.Black: mirrorRanks}
	whiteSign = [chess.NumColors]int{chess.White: 1, chess.Black: -1}
	tables    = newPieceSquareTables(valuesOf(&weights))
)

type squareValue func(chess.PieceType, chess.Square) (int, int)

func valuesOf(w *weightTable) squareValue {
	return w.pieceSquare
}

func (w *weightTable) pieceSquare(pt chess.PieceType, sq chess.Square) (int, int) {
	return w[materialMG[pt]] + w[placementWeight(middlegame, pt, sq)],
		w[materialEG[pt]] + w[placementWeight(endgame, pt, sq)]
}

type pieceSquareTables struct {
	values [chess.NumPieces][chess.NumSquares]packedScore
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
			t.values[pc][sq] = pack(whiteSign[c]*mg, whiteSign[c]*eg)
		}
	}
	return t
}

func (t *pieceSquareTables) sum(p *board.Position, from, to chess.Piece) sums {
	var packed packedScore
	phase := 0
	for pc := from; pc < to; pc++ {
		b := p.Pieces(pc)
		phase += t.phase[pc] * b.Count()
		packed += t.of(pc, b)
	}
	mg, eg := packed.unpack()
	return sums{mg: mg, eg: eg, phase: phase}
}

func (t *pieceSquareTables) of(pc chess.Piece, b chess.Bitboard) packedScore {
	var packed packedScore
	for b != 0 {
		packed += t.values[pc][b.PopLSB()]
	}
	return packed
}

func (s sums) plus(packed packedScore) sums {
	mg, eg := packed.unpack()
	return sums{mg: s.mg + mg, eg: s.eg + eg, phase: s.phase}
}

func (t *pieceSquareTables) kings(p *board.Position) (int, int) {
	white := t.values[chess.WhiteKing][p.Pieces(chess.WhiteKing).LSB()]
	return (white + t.values[chess.BlackKing][p.Pieces(chess.BlackKing).LSB()]).unpack()
}
