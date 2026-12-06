package chess

import "math"

const squareTableSize = math.MaxUint8 + 1

type squareTable [squareTableSize]Bitboard

var (
	knightAttacks = newKnightAttacks()
	kingAttacks   = newKingAttacks()
	pawnAttacks   = newPawnAttacks()
)

func KnightAttacks(sq Square) Bitboard {
	return knightAttacks[sq]
}

func KingAttacks(sq Square) Bitboard {
	return kingAttacks[sq]
}

func PawnAttacks(c Color, sq Square) Bitboard {
	return pawnAttacks[c&(NumColors-1)][sq]
}

func newKnightAttacks() squareTable {
	return leaperTable([][]Direction{
		{North, NorthEast},
		{North, NorthWest},
		{East, NorthEast},
		{East, SouthEast},
		{South, SouthEast},
		{South, SouthWest},
		{West, NorthWest},
		{West, SouthWest},
	})
}

func newKingAttacks() squareTable {
	return leaperTable([][]Direction{
		{North}, {NorthEast}, {East}, {SouthEast}, {South}, {SouthWest}, {West}, {NorthWest},
	})
}

func newPawnAttacks() [NumColors]squareTable {
	return [NumColors]squareTable{
		White: leaperTable([][]Direction{{NorthEast}, {NorthWest}}),
		Black: leaperTable([][]Direction{{SouthEast}, {SouthWest}}),
	}
}

func leaperTable(paths [][]Direction) squareTable {
	var t squareTable
	for sq := range Square(NumSquares) {
		for _, path := range paths {
			t[sq] |= follow(sq.Bitboard(), path)
		}
	}
	return t
}

func follow(b Bitboard, path []Direction) Bitboard {
	for _, d := range path {
		b = b.Shift(d)
	}
	return b
}
