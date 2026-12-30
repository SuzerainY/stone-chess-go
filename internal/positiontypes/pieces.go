package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

var outpostSquares = [chess.NumColors]chess.Bitboard{
	chess.White: spaceFiles & relativeRanks(chess.White, chess.Rank4, chess.Rank6),
	chess.Black: spaceFiles & relativeRanks(chess.Black, chess.Rank4, chess.Rank6),
}

func isOutpost(f *features, c chess.Color, sq chess.Square) bool {
	return chess.PawnAttacks(c.Other(), sq)&f.pawns(c) != 0 && f.pawns(c.Other())&ahead[c][sq] == 0
}

func outpostOf(f *features, c chess.Color) bool {
	for b := f.boards[c][chess.Knight] & outpostSquares[c]; b != 0; {
		if isOutpost(f, c, b.PopLSB()) {
			return true
		}
	}
	return false
}

func outpost(f *features) bool {
	return eitherSide(f, outpostOf)
}
