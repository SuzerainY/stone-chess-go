package positiontypes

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
	backRanks = [chess.NumColors]chess.Bitboard{
		chess.White: relativeRanks(chess.White, chess.Rank1, chess.Rank1),
		chess.Black: relativeRanks(chess.Black, chess.Rank1, chess.Rank1),
	}
	cornerSides     = newCornerSides()
	queensideWing   = files(chess.FileA, chess.FileC)
	wingFiles       = queensideWing | files(chess.FileF, chess.FileH)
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

func newCornerSides() [chess.NumSquares]chess.Bitboard {
	var sides [chess.NumSquares]chess.Bitboard
	for sq := range chess.Square(chess.NumSquares) {
		f := sq.File()
		outward := [2]chess.Bitboard{files(chess.FileA, f), files(f, chess.FileH)}[indicator(f > chess.FileD)]
		sides[sq] = outward &^ f.Bitboard() & sq.Rank().Bitboard()
	}
	return sides
}

func knightAttacks(sq chess.Square, _ chess.Bitboard) chess.Bitboard {
	return chess.KnightAttacks(sq)
}

func queenAttacks(sq chess.Square, occupied chess.Bitboard) chess.Bitboard {
	return chess.BishopAttacks(sq, occupied) | chess.RookAttacks(sq, occupied)
}

func kingUncastledOf(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	king := f.kings[c]
	e.mark(kingRole, king.Bitboard())
	cornerSide := f.boards[c][chess.Rook] & cornerSides[king]
	return e.close(e.holds(onItsFirstRank, backRanks[c].Has(king)) &&
		(e.holds(onTheDOrEFile, centralFiles.Has(king)) ||
			e.atLeast(cornerSideRooks, e.mark(rookRole, cornerSide).Count(), 1)))
}

func kingsUncastled(f *features, e *evidence) bool {
	return e.atLeast(phaseMeasure, f.phase, openingPhase) && bothSides(f, e, kingUncastledOf)
}

func onAWing(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	e.mark(kingRole, f.kings[c].Bitboard())
	return e.close(e.holds(onAWingSquare, wingKingSquares[c].Has(f.kings[c])))
}

func kingsOppositeWings(f *features, e *evidence) bool {
	white, black := f.kings[chess.White], f.kings[chess.Black]
	return bothSides(f, e, onAWing) && e.holds(onOppositeWings, queensideWing.Has(white) != queensideWing.Has(black))
}

func zoneAttackersOf(f *features, e *evidence, c chess.Color, zone chess.Bitboard) int {
	attackers := 0
	for _, a := range pieceAttackers {
		for b := f.boards[c][a.piece]; b != 0; {
			sq := b.PopLSB()
			attacked := a.attacks(sq, f.occupied) & zone
			e.attack(sq, attacked)
			attackers += indicator(attacked != 0)
		}
	}
	return attackers
}

func enemyQueens(f *features, e *evidence, c chess.Color) int {
	return e.mark(enemyQueenRole, f.boards[c.Other()][chess.Queen]).Count()
}

func thinShieldOf(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	king := f.kings[c]
	e.mark(kingRole, king.Bitboard())
	shieldSquares := shieldFiles[king.File()] & shieldRanks[c]
	shield := e.mark(shieldRole, f.pawns(c)&shieldSquares)
	e.mark(openShieldRole, shieldSquares&^f.pawns(c)&^king.Bitboard())
	return e.close(e.holds(onAWingSquare, wingKingSquares[c].Has(king)) &&
		e.atMost(shieldPawns, shield.Count(), maxShieldPawns) &&
		e.atLeast(opponentQueens, enemyQueens(f, e, c), 1) &&
		e.atLeast(zoneAttackers, zoneAttackersOf(f, e, c.Other(), chess.KingAttacks(king)), minZoneAttackers))
}

func thinShield(f *features, e *evidence) bool {
	return eitherSide(f, e, thinShieldOf)
}

func bareCorners(f *features, e *evidence, c chess.Color) bool {
	empty := e.mark(emptyCornerRole, cornerRooks[c]&^f.boards[c][chess.Rook])
	return e.holds(bareHomeFacts[c], empty == cornerRooks[c])
}

func notHomeBesideACornerRook(f *features, e *evidence, c chess.Color) bool {
	return e.holds(notHomeFacts[c], f.kings[c] != homeSquares[c]) || bareCorners(f, e, c)
}

func kingInCenterOf(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	king := e.mark(kingRole, f.kings[c].Bitboard())
	return e.close(e.atLeast(opponentQueens, enemyQueens(f, e, c), 1) &&
		e.holds(onTheDOrEFile, king&centralFiles != 0) &&
		notHomeBesideACornerRook(f, e, c))
}

func kingInCenter(f *features, e *evidence) bool {
	return e.atLeast(pieceValue, f.pieceValue(), halfStartingPieceValue+1) && eitherSide(f, e, kingInCenterOf)
}
