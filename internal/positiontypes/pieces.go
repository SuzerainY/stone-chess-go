package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	outpostFirstRank = chess.Rank4
	outpostLastRank  = chess.Rank6
)

var outpostSquares = [chess.NumColors]chess.Bitboard{
	chess.White: spaceFiles & relativeRanks(chess.White, outpostFirstRank, outpostLastRank),
	chess.Black: spaceFiles & relativeRanks(chess.Black, outpostFirstRank, outpostLastRank),
}

func isOutpost(f *features, e *evidence, c chess.Color, sq chess.Square) bool {
	e.mark(knightRole, sq.Bitboard())
	defenders := e.mark(pawnRole, chess.PawnAttacks(c.Other(), sq)&f.pawns(c))
	checked := e.mark(checkedRole, ahead[c][sq])
	return e.within(ownRank, ownRankOf(c, sq), rankNumber(outpostFirstRank), rankNumber(outpostLastRank)) &&
		e.atLeast(defendingPawns, defenders.Count(), 1) &&
		e.exactly(enemyPawnsAhead, (f.pawns(c.Other())&checked).Count(), 0)
}

func outpostOf(f *features, e *evidence, c chess.Color) bool {
	found := false
	for b := f.boards[c][chess.Knight] & outpostSquares[c]; b != 0; {
		e.open(c)
		found = e.close(isOutpost(f, e, c, b.PopLSB())) || found
	}
	return found
}

func outpost(f *features, e *evidence) bool {
	return eitherSide(f, e, outpostOf)
}
