package chess

import "testing"

type step struct {
	file, rank int
}

var steps = [NumDirections]step{
	North:     {0, 1},
	NorthEast: {1, 1},
	East:      {1, 0},
	SouthEast: {1, -1},
	South:     {0, -1},
	SouthWest: {-1, -1},
	West:      {-1, 0},
	NorthWest: {-1, 1},
}

func onBoard(file, rank int) bool {
	return file >= 0 && file < NumFiles && rank >= 0 && rank < NumRanks
}

func stepped(sq Square, d Direction) Bitboard {
	f, r := int(sq.File())+steps[d].file, int(sq.Rank())+steps[d].rank
	if !onBoard(f, r) {
		return 0
	}
	return NewSquare(File(f), Rank(r)).Bitboard()
}

func TestShiftMovesEverySquareOneStepOrOffTheBoard(t *testing.T) {
	for d := range Direction(NumDirections) {
		for sq := range Square(NumSquares) {
			if got, want := sq.Bitboard().Shift(d), stepped(sq, d); got != want {
				t.Errorf("%v shifted %d = %#016x, want %#016x", sq, d, uint64(got), uint64(want))
			}
		}
	}
}

func TestShiftMovesEverySquareOfAFullBoard(t *testing.T) {
	for d := range Direction(NumDirections) {
		var want Bitboard
		for sq := range Square(NumSquares) {
			want |= stepped(sq, d)
		}
		if got := (^Bitboard(0)).Shift(d); got != want {
			t.Errorf("full board shifted %d = %#016x, want %#016x", d, uint64(got), uint64(want))
		}
	}
}
