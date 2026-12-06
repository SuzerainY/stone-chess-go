package chess

import (
	"math/bits"
	"testing"
)

var (
	knightJumps  = []step{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
	kingSteps    = []step{{0, 1}, {1, 1}, {1, 0}, {1, -1}, {0, -1}, {-1, -1}, {-1, 0}, {-1, 1}}
	pawnCaptures = [NumColors][]step{
		White: {{-1, 1}, {1, 1}},
		Black: {{-1, -1}, {1, -1}},
	}
)

func reached(sq Square, offsets []step) Bitboard {
	var b Bitboard
	for _, o := range offsets {
		f, r := int(sq.File())+o.file, int(sq.Rank())+o.rank
		if onBoard(f, r) {
			b |= NewSquare(File(f), Rank(r)).Bitboard()
		}
	}
	return b
}

func TestLeaperAttacksAreTheOnBoardTargetsOfEveryOffset(t *testing.T) {
	for sq := range Square(NumSquares) {
		checks := []struct {
			name      string
			got, want Bitboard
		}{
			{"knight", KnightAttacks(sq), reached(sq, knightJumps)},
			{"king", KingAttacks(sq), reached(sq, kingSteps)},
			{"white pawn", PawnAttacks(White, sq), reached(sq, pawnCaptures[White])},
			{"black pawn", PawnAttacks(Black, sq), reached(sq, pawnCaptures[Black])},
		}
		for _, c := range checks {
			if c.got != c.want {
				t.Errorf("%s on %v attacks %#016x, want %#016x", c.name, sq, uint64(c.got), uint64(c.want))
			}
		}
	}
}

func TestLeaperAttackCountsAtCornersEdgesAndCentre(t *testing.T) {
	cases := []struct {
		name string
		b    Bitboard
		want int
	}{
		{"knight a1", KnightAttacks(A1), 2},
		{"knight h8", KnightAttacks(H8), 2},
		{"knight b1", KnightAttacks(B1), 3},
		{"knight b2", KnightAttacks(B2), 4},
		{"knight a4", KnightAttacks(A4), 4},
		{"knight c3", KnightAttacks(C3), 8},
		{"knight e5", KnightAttacks(E5), 8},
		{"king a1", KingAttacks(A1), 3},
		{"king h8", KingAttacks(H8), 3},
		{"king e1", KingAttacks(E1), 5},
		{"king a5", KingAttacks(A5), 5},
		{"king d4", KingAttacks(D4), 8},
		{"white pawn a2", PawnAttacks(White, A2), 1},
		{"white pawn h7", PawnAttacks(White, H7), 1},
		{"white pawn e4", PawnAttacks(White, E4), 2},
		{"white pawn e8", PawnAttacks(White, E8), 0},
		{"black pawn a7", PawnAttacks(Black, A7), 1},
		{"black pawn h2", PawnAttacks(Black, H2), 1},
		{"black pawn d5", PawnAttacks(Black, D5), 2},
		{"black pawn d1", PawnAttacks(Black, D1), 0},
	}
	for _, c := range cases {
		if got := c.b.Count(); got != c.want {
			t.Errorf("%s attacks %d squares, want %d", c.name, got, c.want)
		}
	}
}

func TestKnightAndKingAttacksAreSymmetric(t *testing.T) {
	for a := range Square(NumSquares) {
		for b := range Square(NumSquares) {
			if KnightAttacks(a).Has(b) != KnightAttacks(b).Has(a) {
				t.Errorf("knight: %v attacks %v is %v, but the reverse is not", a, b, KnightAttacks(a).Has(b))
			}
			if KingAttacks(a).Has(b) != KingAttacks(b).Has(a) {
				t.Errorf("king: %v attacks %v is %v, but the reverse is not", a, b, KingAttacks(a).Has(b))
			}
		}
	}
}

func TestPawnAttacksReverseWithTheColour(t *testing.T) {
	for a := range Square(NumSquares) {
		for b := range Square(NumSquares) {
			if PawnAttacks(White, a).Has(b) != PawnAttacks(Black, b).Has(a) {
				t.Errorf("white pawn on %v attacks %v is %v, but black pawn on %v attacking %v differs",
					a, b, PawnAttacks(White, a).Has(b), b, a)
			}
		}
	}
}

func TestPawnAttacksMirrorAcrossTheBoardByColour(t *testing.T) {
	const flipRank = NumSquares - NumFiles
	for sq := range Square(NumSquares) {
		mirrored := Bitboard(bits.ReverseBytes64(uint64(PawnAttacks(White, sq^flipRank))))
		if got := PawnAttacks(Black, sq); got != mirrored {
			t.Errorf("black pawn on %v attacks %#016x, want the mirror %#016x", sq, uint64(got), uint64(mirrored))
		}
	}
}

func TestAttackTableEntriesPastH8AreEmpty(t *testing.T) {
	for i := NumSquares; i < squareTableSize; i++ {
		sq := Square(i)
		if KnightAttacks(sq)|KingAttacks(sq)|PawnAttacks(White, sq)|PawnAttacks(Black, sq) != 0 {
			t.Fatalf("index %d has attacks", i)
		}
	}
}
