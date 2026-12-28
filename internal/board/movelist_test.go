package board

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const derivedMoveBound = 323

func TestMoveListKeepsMovesInOrder(t *testing.T) {
	var list MoveList
	moves := []chess.Move{
		chess.NewMove(chess.E2, chess.E4, chess.Normal),
		chess.NewMove(chess.E1, chess.H1, chess.Castling),
		chess.NewPromotion(chess.A7, chess.A8, chess.Knight),
	}
	for _, m := range moves {
		list.add(m)
	}
	if list.Len() != len(moves) || !slices.Equal(list.Moves(), moves) {
		t.Fatalf("list holds %v, want %v", list.Moves(), moves)
	}
}

func mostSquaresReached(reach func(chess.Square) chess.Bitboard) int {
	most := 0
	for sq := range chess.NoSquare {
		most = max(most, reach(sq).Count())
	}
	return most
}

func mostPawnMoves() int {
	most := 0
	for sq := range chess.NoSquare {
		single := sq.Bitboard().Shift(chess.North)
		double := (single & pushedOnce[chess.White]).Shift(chess.North)
		moves := (single | double).Count() + chess.PawnAttacks(chess.White, sq).Count()
		if single&promotionRank[chess.White] != 0 {
			moves *= len(promotionTypes)
		}
		most = max(most, moves)
	}
	return most
}

func bishopOnEmptyBoard(sq chess.Square) chess.Bitboard {
	return chess.BishopAttacks(sq, 0)
}

func rookOnEmptyBoard(sq chess.Square) chess.Bitboard {
	return chess.RookAttacks(sq, 0)
}

func queenOnEmptyBoard(sq chess.Square) chess.Bitboard {
	return bishopOnEmptyBoard(sq) | rookOnEmptyBoard(sq)
}

func mostMovesPerPieceType() [chess.NumPieceTypes]int {
	return [chess.NumPieceTypes]int{
		chess.Pawn:   mostPawnMoves(),
		chess.Knight: mostSquaresReached(chess.KnightAttacks),
		chess.Bishop: mostSquaresReached(bishopOnEmptyBoard),
		chess.Rook:   mostSquaresReached(rookOnEmptyBoard),
		chess.Queen:  mostSquaresReached(queenOnEmptyBoard),
		chess.King:   mostSquaresReached(chess.KingAttacks),
	}
}

func TestNoLegalFENPositionHasMoreMovesThanTheDerivedBound(t *testing.T) {
	most := mostMovesPerPieceType()
	bestPawnSlot := most[chess.Pawn]
	for _, promoted := range promotionTypes {
		bestPawnSlot = max(bestPawnSlot, most[promoted])
	}
	bound := most[chess.King] + castlingRightsPerColor + maxPawns*bestPawnSlot
	for pieceType, n := range initialCounts {
		bound += n * most[pieceType]
	}
	if bound != derivedMoveBound || bound > MaxMoves {
		t.Fatalf("derived bound %d from %v, want %d and at most the list capacity %d",
			bound, most, derivedMoveBound, MaxMoves)
	}
}
