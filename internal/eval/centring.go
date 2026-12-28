package eval

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

var (
	occupiable = newOccupiable()
	pinned     = newPinned()
)

func newPinned() [NumTuned]bool {
	var p [NumTuned]bool
	for h := range numPlacedHalves {
		for _, pt := range mobileTypes {
			p[mobilityWeight(half(h), pt, mobilityReference[pt])] = true
		}
	}
	p[dangerWeight(0)] = true
	return p
}

func Pinned(k int) bool {
	return pinned[k]
}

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

func Centre(p *[NumTuned]float64) {
	for h := range numPlacedHalves {
		for pt := range chess.King {
			p[materials[h][pt]] += centreTable(p, half(h), pt)
		}
		centreTable(p, half(h), chess.King)
		for _, pt := range mobileTypes {
			p[materials[h][pt]] += centreMobility(p, half(h), pt)
		}
	}
	centreDanger(p)
}

func centreDanger(p *[NumTuned]float64) {
	gauge := p[dangerWeight(0)]
	for units := range dangerEntries {
		p[dangerWeight(units)] -= gauge
	}
}

func centreMobility(p *[NumTuned]float64, h half, pt chess.PieceType) float64 {
	gauge := mobilityGauge(p, h, pt)
	for count := range mobilityCounts[pt] {
		p[mobilityWeight(h, pt, count)] -= gauge
	}
	return gauge
}

func mobilityGauge(p *[NumTuned]float64, h half, pt chess.PieceType) float64 {
	return p[mobilityWeight(h, pt, mobilityReference[pt])]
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
