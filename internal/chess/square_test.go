package chess

import "testing"

func TestSquaresAreNumberedRankByRankFromA1(t *testing.T) {
	cases := []struct {
		sq   Square
		want uint8
	}{
		{A1, 0}, {H1, 7}, {A2, 8}, {E4, 28}, {D5, 35}, {A8, 56}, {H8, 63},
	}
	for _, c := range cases {
		if uint8(c.sq) != c.want {
			t.Errorf("%v = %d, want %d", c.sq, c.sq, c.want)
		}
	}
}

func TestNewSquareRoundTripsFileAndRank(t *testing.T) {
	for r := range Rank(NumRanks) {
		for f := range File(NumFiles) {
			sq := NewSquare(f, r)
			if sq.File() != f || sq.Rank() != r {
				t.Errorf("NewSquare(%d, %d) = %d with file %d rank %d", f, r, sq, sq.File(), sq.Rank())
			}
		}
	}
}

func TestEverySquareIsBuiltFromItsFileAndRank(t *testing.T) {
	for sq := range Square(NumSquares) {
		if got := NewSquare(sq.File(), sq.Rank()); got != sq {
			t.Errorf("NewSquare(%d.File(), %d.Rank()) = %d", sq, sq, got)
		}
	}
}

func TestSquareStringIsAlgebraic(t *testing.T) {
	cases := []struct {
		sq   Square
		want string
	}{
		{A1, "a1"}, {H1, "h1"}, {E4, "e4"}, {C6, "c6"}, {A8, "a8"}, {H8, "h8"},
	}
	for _, c := range cases {
		if got := c.sq.String(); got != c.want {
			t.Errorf("Square(%d).String() = %q, want %q", c.sq, got, c.want)
		}
	}
}

func TestSquareStringIsTheFileLetterThenTheRankDigit(t *testing.T) {
	const files, ranks = "abcdefgh", "12345678"
	for sq := range Square(NumSquares) {
		want := files[sq.File():sq.File()+1] + ranks[sq.Rank():sq.Rank()+1]
		if got := sq.String(); got != want {
			t.Errorf("Square(%d).String() = %q, want %q", sq, got, want)
		}
	}
}

func TestNoSquareIsJustPastH8AndPrintsAsTheFenDash(t *testing.T) {
	if NoSquare != H8+1 || NoSquare.String() != "-" {
		t.Fatalf("NoSquare = %d printing %q, want %d printing \"-\"", NoSquare, NoSquare.String(), H8+1)
	}
}

func TestSquareStringDoesNotAllocate(t *testing.T) {
	sq := E4
	if allocs := testing.AllocsPerRun(100, func() { _ = sq.String() }); allocs != 0 {
		t.Fatalf("Square.String allocates %v times per call", allocs)
	}
}
