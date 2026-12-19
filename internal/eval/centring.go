package eval

import "github.com/SuzerainY/stone-chess-go/internal/chess"

var occupiable = newOccupiable()

func newOccupiable() [chess.NumPieceTypes]chess.Bitboard {
	var o [chess.NumPieceTypes]chess.Bitboard
	for pt := range chess.NoPieceType {
		o[pt] = ^chess.Bitboard(0)
	}
	o[chess.Pawn] &^= chess.Rank1.Bitboard() | chess.Rank8.Bitboard()
	return o
}

func Occupiable(pt chess.PieceType) chess.Bitboard {
	return occupiable[pt]
}

func CentrePlacement(p *[NumTuned]float64) {
	for h := range numPlacedHalves {
		for pt := range chess.King {
			p[materials[h][pt]] += centreTable(p, half(h), pt)
		}
		centreTable(p, half(h), chess.King)
	}
}

func centreTable(p *[NumTuned]float64, h half, pt chess.PieceType) float64 {
	squares := occupiable[pt]
	sum := 0.0
	for b := squares; b != 0; {
		sum += p[placementWeight(h, pt, b.PopLSB())]
	}
	mean := sum / float64(squares.Count())
	for b := squares; b != 0; {
		p[placementWeight(h, pt, b.PopLSB())] -= mean
	}
	return mean
}
