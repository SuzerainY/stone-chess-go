package positiontypes

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const maxPhase = 24

var (
	phaseUnits    = [chess.NumPieceTypes]int{chess.Knight: 1, chess.Bishop: 1, chess.Rook: 2, chess.Queen: 4}
	materialUnits = [chess.NumPieceTypes]int{
		chess.Pawn: 1, chess.Knight: 3, chess.Bishop: 3, chess.Rook: 5, chess.Queen: 9,
	}
	pieceUnits = [chess.NumPieceTypes]int{chess.Knight: 3, chess.Bishop: 3, chess.Rook: 5}
	colors     = [chess.NumColors]chess.Color{chess.White, chess.Black}
)

type counts [chess.NumPieceTypes]int

type features struct {
	boards   [chess.NumColors][chess.NumPieceTypes]chess.Bitboard
	occupied chess.Bitboard
	counts   [chess.NumColors]counts
	sides    [chess.NumPieceTypes][chess.NumColors]int
	minors   [chess.NumColors]int
	halves   [numHalves][chess.NumColors]int
	kings    [chess.NumColors]chess.Square
	side     chess.Color
	material [chess.NumColors]int
	pieces   [chess.NumColors]int
	phase    int
	men      int
	moves    moveCounts
	safe     []chess.Move
}

func (f *features) read(p *board.Position) {
	*f = features{side: p.Side(), safe: f.safe[:0]}
	for _, c := range colors {
		f.kings[c] = p.Pieces(chess.NewPiece(c, chess.King)).LSB()
		for t := range chess.PieceType(chess.NumPieceTypes) {
			f.boards[c][t] = p.Pieces(chess.NewPiece(c, t))
			f.occupied |= f.boards[c][t]
			n := f.boards[c][t].Count()
			f.counts[c][t] = n
			f.sides[t][c] = n
			f.material[c] += n * materialUnits[t]
			f.pieces[c] += n * pieceUnits[t]
			f.phase += n * phaseUnits[t]
			f.men += n
		}
		f.minors[c] = f.counts[c][chess.Knight] + f.counts[c][chess.Bishop]
		for h := range numHalves {
			f.halves[h][c] = (f.boards[c][chess.Pawn] & boardHalves[h]).Count()
		}
	}
	f.phase = min(f.phase, maxPhase)
	f.moves = countMoves(p, &f.safe)
}

func (f *features) pawns(c chess.Color) chess.Bitboard {
	return f.boards[c][chess.Pawn]
}

func (f *features) pieceValue() int {
	value := 0
	for _, c := range colors {
		value += f.pieces[c] + f.counts[c][chess.Queen]*materialUnits[chess.Queen]
	}
	return value
}

func (f *features) queens() int {
	return f.counts[chess.White][chess.Queen] + f.counts[chess.Black][chess.Queen]
}

func (f *features) stronger() chess.Color {
	return chess.Color(indicator(f.material[chess.Black] > f.material[chess.White]))
}

func (f *features) ahead() fact {
	white, black := f.material[chess.White], f.material[chess.Black]
	return aheadFacts[1+indicator(white > black)-indicator(black > white)]
}

func (f *features) allPawns() chess.Bitboard {
	return f.pawns(chess.White) | f.pawns(chess.Black)
}

type sideRule func(*features, *evidence, chess.Color) bool

func eitherSide(f *features, e *evidence, holds sideRule) bool {
	white, black := holds(f, e, chess.White), holds(f, e, chess.Black)
	return white || black
}

func bothSides(f *features, e *evidence, holds sideRule) bool {
	white, black := holds(f, e, chess.White), holds(f, e, chess.Black)
	return white && black
}

func abs(x int) int {
	return max(x, -x)
}
