package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

func (p *Position) AttackersTo(sq chess.Square, occ chess.Bitboard) chess.Bitboard {
	return p.pawnAttackersTo(sq) |
		chess.KnightAttacks(sq)&p.both(chess.WhiteKnight, chess.BlackKnight) |
		chess.KingAttacks(sq)&p.both(chess.WhiteKing, chess.BlackKing) |
		chess.BishopAttacks(sq, occ)&p.diagonalSliders() |
		chess.RookAttacks(sq, occ)&p.straightSliders()
}

func (p *Position) pawnAttackersTo(sq chess.Square) chess.Bitboard {
	return chess.PawnAttacks(chess.Black, sq)&p.pieces[chess.WhitePawn] |
		chess.PawnAttacks(chess.White, sq)&p.pieces[chess.BlackPawn]
}

func (p *Position) both(white, black chess.Piece) chess.Bitboard {
	return p.pieces[white] | p.pieces[black]
}

func (p *Position) diagonalSliders() chess.Bitboard {
	return p.both(chess.WhiteBishop, chess.BlackBishop) | p.both(chess.WhiteQueen, chess.BlackQueen)
}

func (p *Position) straightSliders() chess.Bitboard {
	return p.both(chess.WhiteRook, chess.BlackRook) | p.both(chess.WhiteQueen, chess.BlackQueen)
}
