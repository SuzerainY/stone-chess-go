package chess

import (
	"slices"
	"testing"
)

func TestSquareBitboardHoldsOnlyThatSquare(t *testing.T) {
	for sq := range Square(NumSquares) {
		b := sq.Bitboard()
		if b.Count() != 1 || !b.Has(sq) || b.LSB() != sq {
			t.Errorf("%v.Bitboard() = %#016x", sq, uint64(b))
		}
	}
}

func TestFileBitboardHoldsTheEightSquaresOfThatFile(t *testing.T) {
	for f := range File(NumFiles) {
		b := f.Bitboard()
		for sq := range Square(NumSquares) {
			if b.Has(sq) != (sq.File() == f) {
				t.Errorf("File(%d).Bitboard().Has(%v) = %v", f, sq, b.Has(sq))
			}
		}
	}
}

func TestRankBitboardHoldsTheEightSquaresOfThatRank(t *testing.T) {
	for r := range Rank(NumRanks) {
		b := r.Bitboard()
		for sq := range Square(NumSquares) {
			if b.Has(sq) != (sq.Rank() == r) {
				t.Errorf("Rank(%d).Bitboard().Has(%v) = %v", r, sq, b.Has(sq))
			}
		}
	}
}

func TestCountIsTheNumberOfSquares(t *testing.T) {
	cases := []struct {
		b    Bitboard
		want int
	}{
		{0, 0}, {A1.Bitboard(), 1}, {H8.Bitboard() | A1.Bitboard(), 2}, {FileC.Bitboard(), 8}, {^Bitboard(0), 64},
	}
	for _, c := range cases {
		if got := c.b.Count(); got != c.want {
			t.Errorf("%#016x.Count() = %d, want %d", uint64(c.b), got, c.want)
		}
	}
}

func TestPopLSBVisitsEverySquareInAscendingOrder(t *testing.T) {
	want := []Square{B1, E4, G6, H8}
	var b Bitboard
	for _, sq := range want {
		b |= sq.Bitboard()
	}
	var got []Square
	for b != 0 {
		got = append(got, b.PopLSB())
	}
	if !slices.Equal(got, want) {
		t.Fatalf("PopLSB order = %v, want %v", got, want)
	}
}

func TestDarkSquaresAreThoseWithAnEvenFileAndRankSum(t *testing.T) {
	for sq := range NoSquare {
		dark := (int(sq.File())+int(sq.Rank()))%2 == 0
		if DarkSquares.Has(sq) != dark {
			t.Fatalf("%v: dark = %v, want %v", sq, DarkSquares.Has(sq), dark)
		}
	}
}
