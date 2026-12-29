package positiontags

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	openingPhase           = 17
	halfStartingPieceValue = 31
	maxShieldPawns         = 1
	minZoneAttackers       = 2
)

type pieceAttacks struct {
	piece   chess.PieceType
	attacks func(chess.Square, chess.Bitboard) chess.Bitboard
}

var (
	homeSquares = [chess.NumColors]chess.Square{chess.White: chess.E1, chess.Black: chess.E8}
	cornerRooks = [chess.NumColors]chess.Bitboard{
		chess.White: chess.A1.Bitboard() | chess.H1.Bitboard(),
		chess.Black: chess.A8.Bitboard() | chess.H8.Bitboard(),
	}
	wingFiles       = files(chess.FileA, chess.FileC) | files(chess.FileF, chess.FileH)
	wingKingSquares = [chess.NumColors]chess.Bitboard{
		chess.White: wingFiles & relativeRanks(chess.White, chess.Rank1, chess.Rank2),
		chess.Black: wingFiles & relativeRanks(chess.Black, chess.Rank1, chess.Rank2),
	}
	shieldRanks = [chess.NumColors]chess.Bitboard{
		chess.White: relativeRanks(chess.White, chess.Rank2, chess.Rank3),
		chess.Black: relativeRanks(chess.Black, chess.Rank2, chess.Rank3),
	}
	shieldFiles    = newShieldFiles()
	pieceAttackers = [...]pieceAttacks{
		{chess.Knight, knightAttacks},
		{chess.Bishop, chess.BishopAttacks},
		{chess.Rook, chess.RookAttacks},
		{chess.Queen, queenAttacks},
	}
)

func newShieldFiles() [chess.NumFiles]chess.Bitboard {
	var shields [chess.NumFiles]chess.Bitboard
	for f := range chess.File(chess.NumFiles) {
		first := min(max(f, chess.FileB), chess.FileG) - 1
		shields[f] = files(first, first+2)
	}
	return shields
}

func knightAttacks(sq chess.Square, _ chess.Bitboard) chess.Bitboard {
	return chess.KnightAttacks(sq)
}

func queenAttacks(sq chess.Square, occupied chess.Bitboard) chess.Bitboard {
	return chess.BishopAttacks(sq, occupied) | chess.RookAttacks(sq, occupied)
}

func kingsUncastled(f *features) bool {
	return f.phase >= openingPhase && f.kings[chess.White] == chess.E1 && f.kings[chess.Black] == chess.E8
}

func kingsOppositeWings(f *features) bool {
	return f.wings
}

func zoneAttackers(f *features, c chess.Color, zone chess.Bitboard) int {
	n := 0
	for _, a := range pieceAttackers {
		for b := f.boards[c][a.piece]; b != 0; {
			n += indicator(a.attacks(b.PopLSB(), f.occupied)&zone != 0)
		}
	}
	return n
}

func thinShieldOf(f *features, c chess.Color) bool {
	king, them := f.kings[c], c.Other()
	shield := f.pawns(c) & shieldFiles[king.File()] & shieldRanks[c]
	return wingKingSquares[c].Has(king) && shield.Count() <= maxShieldPawns && f.counts[them][chess.Queen] > 0 &&
		zoneAttackers(f, them, chess.KingAttacks(king)) >= minZoneAttackers
}

func thinShield(f *features) bool {
	return eitherSide(f, thinShieldOf)
}

func atHomeBesideACornerRook(f *features, c chess.Color) bool {
	return f.kings[c] == homeSquares[c] && f.boards[c][chess.Rook]&cornerRooks[c] != 0
}

func kingInCenterOf(f *features, c chess.Color) bool {
	king := f.kings[c].Bitboard()
	return f.counts[c.Other()][chess.Queen] > 0 && king&centralFiles != 0 && !atHomeBesideACornerRook(f, c)
}

func kingInCenter(f *features) bool {
	return f.pieceValue() > halfStartingPieceValue && eitherSide(f, kingInCenterOf)
}
