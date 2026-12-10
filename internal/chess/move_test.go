package chess

import "testing"

var promotionPieces = []PieceType{Knight, Bishop, Rook, Queen}

func build(from, to Square, kind MoveKind, promoted PieceType) Move {
	if kind == Promotion {
		return NewPromotion(from, to, promoted)
	}
	return NewMove(from, to, kind)
}

func TestNewMoveRoundTripsFromToAndKind(t *testing.T) {
	for _, kind := range []MoveKind{Normal, EnPassant, Castling} {
		for from := range Square(NumSquares) {
			for to := range Square(NumSquares) {
				m := NewMove(from, to, kind)
				if m.From() != from || m.To() != to || m.Kind() != kind {
					t.Fatalf("NewMove(%v, %v, %d) decodes as %v %v %d", from, to, kind, m.From(), m.To(), m.Kind())
				}
			}
		}
	}
}

func TestNewPromotionRoundTripsFromToAndPiece(t *testing.T) {
	for _, promoted := range promotionPieces {
		for from := range Square(NumSquares) {
			for to := range Square(NumSquares) {
				m := NewPromotion(from, to, promoted)
				if m.From() != from || m.To() != to || m.Kind() != Promotion || m.Promotion() != promoted {
					t.Fatalf("NewPromotion(%v, %v, %v) decodes as %v %v %d %v",
						from, to, promoted, m.From(), m.To(), m.Kind(), m.Promotion())
				}
			}
		}
	}
}

func TestEveryValueBuiltByTheConstructorsDecodesToItself(t *testing.T) {
	built := 0
	for v := range 1 << 16 {
		m := Move(v)
		canonical := m.Kind() == Promotion || m.Promotion() == Knight
		if got := build(m.From(), m.To(), m.Kind(), m.Promotion()); (got == m) != canonical {
			t.Fatalf("Move(%#04x) rebuilds as %#04x; canonical %v", v, uint16(got), canonical)
		}
		if canonical {
			built++
		}
	}
	if want := NumSquares * NumSquares * (NumMoveKinds - 1 + len(promotionPieces)); built != want {
		t.Fatalf("%d values are built by the constructors, want %d", built, want)
	}
}

func TestMoveStringIsTheUCIForm(t *testing.T) {
	cases := []struct {
		m    Move
		want string
	}{
		{NewMove(E2, E4, Normal), "e2e4"},
		{NewMove(G8, F6, Normal), "g8f6"},
		{NewMove(E1, H1, Castling), "e1g1"},
		{NewMove(E1, A1, Castling), "e1c1"},
		{NewMove(E8, H8, Castling), "e8g8"},
		{NewMove(E8, A8, Castling), "e8c8"},
		{NewMove(E5, D6, EnPassant), "e5d6"},
		{NewPromotion(E7, E8, Queen), "e7e8q"},
		{NewPromotion(B7, A8, Rook), "b7a8r"},
		{NewPromotion(A2, A1, Knight), "a2a1n"},
		{NewPromotion(H2, G1, Bishop), "h2g1b"},
	}
	for _, c := range cases {
		if got := c.m.String(); got != c.want {
			t.Errorf("%#04x.String() = %q, want %q", uint16(c.m), got, c.want)
		}
	}
}

func TestCastlingStringIsTheKingsDestinationWhereverKingAndRookStand(t *testing.T) {
	cases := []struct {
		king, rook Square
		want       string
	}{
		{G1, H1, "g1g1"},
		{B1, A1, "b1c1"},
		{F1, G1, "f1g1"},
		{C8, B8, "c8c8"},
		{B8, H8, "b8g8"},
		{G8, A8, "g8c8"},
	}
	for _, c := range cases {
		if got := NewMove(c.king, c.rook, Castling).String(); got != c.want {
			t.Errorf("king %v takes rook %v writes %q, want %q", c.king, c.rook, got, c.want)
		}
	}
}

func TestMoveStringAllocatesOnlyTheResult(t *testing.T) {
	m := NewPromotion(E7, E8, Queen)
	if allocs := testing.AllocsPerRun(100, func() { _ = m.String() }); allocs > 1 {
		t.Fatalf("Move.String allocates %v times per call, want at most 1", allocs)
	}
}
