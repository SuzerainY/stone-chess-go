package chess

import "testing"

func abs(n int) int {
	return max(n, -n)
}

func aligned(a, b Square) bool {
	df := int(b.File()) - int(a.File())
	dr := int(b.Rank()) - int(a.Rank())
	return a != b && (df == 0 || dr == 0 || abs(df) == abs(dr))
}

func collinear(a, b, c Square) bool {
	ab := [2]int{int(b.File()) - int(a.File()), int(b.Rank()) - int(a.Rank())}
	ac := [2]int{int(c.File()) - int(a.File()), int(c.Rank()) - int(a.Rank())}
	return ab[0]*ac[1] == ab[1]*ac[0]
}

func strictlyInside(a, b, c Square) bool {
	inRange := func(x, lo, hi int) bool { return min(lo, hi) <= x && x <= max(lo, hi) }
	return c != a && c != b &&
		inRange(int(c.File()), int(a.File()), int(b.File())) && inRange(int(c.Rank()), int(a.Rank()), int(b.Rank()))
}

func lineAndBetweenByCoordinates(a, b Square) (Bitboard, Bitboard) {
	var line, between Bitboard
	if !aligned(a, b) {
		return 0, 0
	}
	for c := range NoSquare {
		if collinear(a, b, c) {
			line |= c.Bitboard()
			if strictlyInside(a, b, c) {
				between |= c.Bitboard()
			}
		}
	}
	return line, between
}

func TestLineAndBetweenMatchSquareCoordinatesForEveryPair(t *testing.T) {
	for a := range NoSquare {
		for b := range NoSquare {
			line, between := lineAndBetweenByCoordinates(a, b)
			if Line(a, b) != line || Between(a, b) != between {
				t.Fatalf("%v %v: Line %#x Between %#x, want %#x %#x", a, b, Line(a, b), Between(a, b), line, between)
			}
		}
	}
}

func TestLineRunsEdgeToEdge(t *testing.T) {
	if got, want := Line(B2, C3), A1.Bitboard()|B2.Bitboard()|C3.Bitboard()|D4.Bitboard()|E5.Bitboard()|
		F6.Bitboard()|G7.Bitboard()|H8.Bitboard(); got != want {
		t.Fatalf("Line(b2, c3) = %#x, want the a1-h8 diagonal %#x", got, want)
	}
}

func TestUnalignedSquaresHaveNoLineAndNothingBetween(t *testing.T) {
	for _, pair := range [][2]Square{{A1, B3}, {E4, E4}, {C1, H5}} {
		if Line(pair[0], pair[1]) != 0 || Between(pair[0], pair[1]) != 0 {
			t.Errorf("%v %v: Line %#x, Between %#x, want 0 and 0",
				pair[0], pair[1], Line(pair[0], pair[1]), Between(pair[0], pair[1]))
		}
	}
}

func TestOppositeDirectionsUndoEachOther(t *testing.T) {
	for d := range Direction(NumDirections) {
		if got := D4.Bitboard().Shift(d).Shift(d ^ oppositeDirection); got != D4.Bitboard() {
			t.Errorf("direction %d then %d from d4 gives %#x", d, d^oppositeDirection, got)
		}
	}
}
