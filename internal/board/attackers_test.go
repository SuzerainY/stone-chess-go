package board

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func squares(sqs ...chess.Square) chess.Bitboard {
	var b chess.Bitboard
	for _, sq := range sqs {
		b |= sq.Bitboard()
	}
	return b
}

func TestAttackersToFindsEveryPieceThatAttacksTheSquare(t *testing.T) {
	cases := []struct {
		name   string
		pieces []placement
		target chess.Square
		want   chess.Bitboard
	}{
		{"white pawn attacks diagonally up", []placement{{chess.WhitePawn, chess.E4}}, chess.D5, squares(chess.E4)},
		{"white pawn does not attack straight ahead", []placement{{chess.WhitePawn, chess.E4}}, chess.E5, 0},
		{"white pawn does not attack backwards", []placement{{chess.WhitePawn, chess.E4}}, chess.D3, 0},
		{"black pawn attacks diagonally down", []placement{{chess.BlackPawn, chess.E5}}, chess.F4, squares(chess.E5)},
		{"black pawn does not attack backwards", []placement{{chess.BlackPawn, chess.E5}}, chess.D6, 0},
		{"knight", []placement{{chess.WhiteKnight, chess.G1}}, chess.F3, squares(chess.G1)},
		{"king", []placement{{chess.BlackKing, chess.E8}}, chess.D7, squares(chess.E8)},
		{"bishop along an open diagonal", []placement{{chess.WhiteBishop, chess.C1}}, chess.H6, squares(chess.C1)},
		{
			"bishop stops at the first blocker",
			[]placement{{chess.WhiteBishop, chess.C1}, {chess.BlackPawn, chess.E3}},
			chess.H6, 0,
		},
		{
			"bishop attacks the blocker itself",
			[]placement{{chess.WhiteBishop, chess.C1}, {chess.BlackPawn, chess.E3}},
			chess.E3, squares(chess.C1),
		},
		{"rook along an open file", []placement{{chess.WhiteRook, chess.A1}}, chess.A8, squares(chess.A1)},
		{"queen along a file", []placement{{chess.BlackQueen, chess.D8}}, chess.D1, squares(chess.D8)},
		{"queen along a diagonal", []placement{{chess.BlackQueen, chess.D8}}, chess.H4, squares(chess.D8)},
		{
			"attackers of both colours and every type at once",
			[]placement{
				{chess.WhitePawn, chess.D4},
				{chess.BlackKnight, chess.F7},
				{chess.WhiteRook, chess.E1},
				{chess.BlackBishop, chess.B8},
				{chess.WhiteKing, chess.F6},
				{chess.BlackPawn, chess.E6},
			},
			chess.E5, squares(chess.D4, chess.F7, chess.E1, chess.B8, chess.F6),
		},
	}
	for _, c := range cases {
		p := positionWith(c.pieces...)
		if got := p.AttackersTo(c.target, p.occupied()); got != c.want {
			t.Errorf("%s: attackers of %v = %#016x, want %#016x", c.name, c.target, uint64(got), uint64(c.want))
		}
	}
}

func TestAttackersToSeesThroughSquaresRemovedFromTheOccupancy(t *testing.T) {
	p := positionWith(placement{chess.WhiteRook, chess.A1}, placement{chess.WhitePawn, chess.A4})
	if got := p.AttackersTo(chess.A8, p.occupied()&^chess.A4.Bitboard()); got != squares(chess.A1) {
		t.Fatalf("attackers of a8 with a4 lifted = %#016x, want a1", uint64(got))
	}
}

func forwardAttacks(pc chess.Piece, from chess.Square, occ chess.Bitboard) chess.Bitboard {
	byType := [chess.NumPieceTypes]chess.Bitboard{
		chess.Pawn:   chess.PawnAttacks(pc.Color(), from),
		chess.Knight: chess.KnightAttacks(from),
		chess.Bishop: chess.BishopAttacks(from, occ),
		chess.Rook:   chess.RookAttacks(from, occ),
		chess.Queen:  chess.BishopAttacks(from, occ) | chess.RookAttacks(from, occ),
		chess.King:   chess.KingAttacks(from),
	}
	return byType[pc.Type()]
}

func randomPosition(rng *chess.SplitMix, pieces int) Position {
	p := emptyPosition()
	for placed := 0; placed < pieces; {
		sq := chess.Square(rng.Next() % chess.NumSquares)
		if p.board[sq] == chess.NoPiece {
			p.put(chess.Piece(rng.Next()%chess.NumPieces), sq)
			placed++
		}
	}
	return p
}

func TestAttackersToAgreesWithTheAttacksOfEveryPiece(t *testing.T) {
	const positions, piecesPerPosition = 500, 20
	rng := chess.SplitMix(3)
	for range positions {
		p := randomPosition(&rng, piecesPerPosition)
		occ := p.occupied()
		var want [chess.NumSquares]chess.Bitboard
		for b := occ; b != 0; {
			from := b.PopLSB()
			for to := forwardAttacks(p.board[from], from, occ); to != 0; {
				want[to.PopLSB()] |= from.Bitboard()
			}
		}
		for sq := range chess.NoSquare {
			if got := p.AttackersTo(sq, occ); got != want[sq] {
				t.Fatalf("attackers of %v = %#016x, want %#016x", sq, uint64(got), uint64(want[sq]))
			}
		}
	}
}
