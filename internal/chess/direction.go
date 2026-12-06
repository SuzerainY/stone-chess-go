package chess

import "math/bits"

type Direction uint8

const NumDirections = 8

const (
	North Direction = iota
	NorthEast
	East
	SouthEast
	South
	SouthWest
	West
	NorthWest
)

type shift struct {
	rotation int
	keep     Bitboard
}

var shifts = [NumDirections]shift{
	North:     {NumFiles, ^Rank8.Bitboard()},
	NorthEast: {NumFiles + 1, ^(Rank8.Bitboard() | FileH.Bitboard())},
	East:      {1, ^FileH.Bitboard()},
	SouthEast: {1 - NumFiles, ^(Rank1.Bitboard() | FileH.Bitboard())},
	South:     {-NumFiles, ^Rank1.Bitboard()},
	SouthWest: {-NumFiles - 1, ^(Rank1.Bitboard() | FileA.Bitboard())},
	West:      {-1, ^FileA.Bitboard()},
	NorthWest: {NumFiles - 1, ^(Rank8.Bitboard() | FileA.Bitboard())},
}

func (b Bitboard) Shift(d Direction) Bitboard {
	s := shifts[d]
	return Bitboard(bits.RotateLeft64(uint64(b&s.keep), s.rotation))
}
