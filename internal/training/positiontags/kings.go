package positiontags

import "github.com/SuzerainY/stone-chess-go/internal/chess"

const (
	openingPhase  = 17
	queensOnPhase = 15
)

var (
	homeSquares = [chess.NumColors]chess.Square{chess.White: chess.E1, chess.Black: chess.E8}
	cornerRooks = [chess.NumColors]chess.Bitboard{
		chess.White: chess.A1.Bitboard() | chess.H1.Bitboard(),
		chess.Black: chess.A8.Bitboard() | chess.H8.Bitboard(),
	}
	firstTwoRanks = [chess.NumColors]chess.Bitboard{
		chess.White: relativeRanks(chess.White, chess.Rank1, chess.Rank2),
		chess.Black: relativeRanks(chess.Black, chess.Rank1, chess.Rank2),
	}
)

func kingsUncastled(f *features) bool {
	return f.phase >= openingPhase && f.kings[chess.White] == chess.E1 && f.kings[chess.Black] == chess.E8
}

func kingsOppositeWings(f *features) bool {
	return f.shapes.oppositeWings
}

func thinShield(f *features) bool {
	return f.shapes.thinShield
}

func atHomeBesideACornerRook(f *features, c chess.Color) bool {
	return f.kings[c] == homeSquares[c] && f.boards[c][chess.Rook]&cornerRooks[c] != 0
}

func kingInCentreOf(f *features, c chess.Color) bool {
	king := f.kings[c].Bitboard()
	return f.counts[c.Other()][chess.Queen] > 0 && king&centralFiles&firstTwoRanks[c] != 0 &&
		!atHomeBesideACornerRook(f, c)
}

func kingInCentre(f *features) bool {
	return f.phase >= queensOnPhase && eitherSide(f, kingInCentreOf)
}
