package chess

import "testing"

func TestNewPieceRoundTripsColourAndType(t *testing.T) {
	for c := range Color(NumColors) {
		for pt := range PieceType(NumPieceTypes) {
			p := NewPiece(c, pt)
			if p.Color() != c || p.Type() != pt {
				t.Errorf("NewPiece(%v, %v) = %d with colour %v type %v", c, pt, p, p.Color(), p.Type())
			}
		}
	}
}

func TestPiecesFillTheRangeBelowNumPieces(t *testing.T) {
	var seen [NumPieces]bool
	for c := range Color(NumColors) {
		for pt := range PieceType(NumPieceTypes) {
			p := NewPiece(c, pt)
			if int(p) >= NumPieces || seen[p] {
				t.Fatalf("NewPiece(%v, %v) = %d is out of range or repeated", c, pt, p)
			}
			seen[p] = true
		}
	}
}

func TestPieceConstantsMatchNewPiece(t *testing.T) {
	cases := []struct {
		p    Piece
		c    Color
		pt   PieceType
		name string
	}{
		{WhitePawn, White, Pawn, "P"},
		{BlackPawn, Black, Pawn, "p"},
		{WhiteKnight, White, Knight, "N"},
		{BlackKnight, Black, Knight, "n"},
		{WhiteBishop, White, Bishop, "B"},
		{BlackBishop, Black, Bishop, "b"},
		{WhiteRook, White, Rook, "R"},
		{BlackRook, Black, Rook, "r"},
		{WhiteQueen, White, Queen, "Q"},
		{BlackQueen, Black, Queen, "q"},
		{WhiteKing, White, King, "K"},
		{BlackKing, Black, King, "k"},
	}
	for _, c := range cases {
		if got := NewPiece(c.c, c.pt); got != c.p {
			t.Errorf("NewPiece(%v, %v) = %d, want %d", c.c, c.pt, got, c.p)
		}
		if got := c.p.String(); got != c.name {
			t.Errorf("Piece(%d).String() = %q, want %q", c.p, got, c.name)
		}
	}
}

func TestNoPieceIsJustPastTheTwelvePieces(t *testing.T) {
	if NoPiece != NumPieces || NoPiece.String() != "." {
		t.Fatalf("NoPiece = %d printing %q, want %d printing \".\"", NoPiece, NoPiece.String(), NumPieces)
	}
}

func TestNoPieceHasTheNoPieceType(t *testing.T) {
	if NoPiece.Type() != NoPieceType || NoPieceType.String() != "." {
		t.Fatalf("NoPiece.Type() = %d printing %q, want NoPieceType printing \".\"",
			NoPiece.Type(), NoPieceType.String())
	}
}

func TestEveryPieceIncludingNoPiecePrintsWithItsTypeAndColour(t *testing.T) {
	for p := range NoPiece + 1 {
		if p.String() == "" || p.Type().String() == "" || p.Color().String() == "" {
			t.Errorf("Piece(%d) prints %q, type %q, colour %q", p, p.String(), p.Type().String(), p.Color().String())
		}
	}
}

func TestPieceTypeStringIsTheLowerCaseLetter(t *testing.T) {
	want := []string{Pawn: "p", Knight: "n", Bishop: "b", Rook: "r", Queen: "q", King: "k"}
	for pt := range PieceType(NumPieceTypes) {
		if got := pt.String(); got != want[pt] {
			t.Errorf("PieceType(%d).String() = %q, want %q", pt, got, want[pt])
		}
	}
}
