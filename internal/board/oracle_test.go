package board

import "github.com/SuzerainY/stone-chess-go/internal/chess"

var (
	pushedOnce     = [chess.NumColors]chess.Rank{chess.White: chess.Rank3, chess.Black: chess.Rank6}
	promotionRank  = [chess.NumColors]chess.Rank{chess.White: chess.Rank8, chess.Black: chess.Rank1}
	promotionTypes = []chess.PieceType{chess.Queen, chess.Rook, chess.Bishop, chess.Knight}
)

func legalMoves(p *Position) []chess.Move {
	var legal []chess.Move
	for _, m := range pseudoLegalMoves(p) {
		if leavesKingSafe(p, m) {
			legal = append(legal, m)
		}
	}
	return legal
}

func leavesKingSafe(p *Position, m chess.Move) bool {
	us := p.side
	u := p.Make(m)
	safe := p.checkers(us) == 0
	p.Unmake(m, u)
	return safe
}

func pseudoLegalMoves(p *Position) []chess.Move {
	var moves []chess.Move
	for own := p.colors[p.side]; own != 0; {
		from := own.PopLSB()
		for to := p.targets(from) &^ p.colors[p.side]; to != 0; {
			moves = p.appendMoves(moves, from, to.PopLSB())
		}
	}
	return p.appendCastling(moves)
}

func (p *Position) targets(from chess.Square) chess.Bitboard {
	occ := p.occupied()
	switch p.board[from].Type() {
	case chess.Pawn:
		return p.pawnTargets(from)
	case chess.Knight:
		return chess.KnightAttacks(from)
	case chess.Bishop:
		return chess.BishopAttacks(from, occ)
	case chess.Rook:
		return chess.RookAttacks(from, occ)
	case chess.Queen:
		return chess.BishopAttacks(from, occ) | chess.RookAttacks(from, occ)
	case chess.King:
		return chess.KingAttacks(from)
	case chess.NoPieceType:
		return 0
	}
	return 0
}

func (p *Position) pawnTargets(from chess.Square) chess.Bitboard {
	us, empty := p.side, ^p.occupied()
	once := from.Bitboard().Shift(forward[us]) & empty
	twice := (once & pushedOnce[us].Bitboard()).Shift(forward[us]) & empty
	captures := chess.PawnAttacks(us, from) & (p.colors[us.Other()] | p.ep.Bitboard())
	return once | twice | captures
}

func (p *Position) appendMoves(moves []chess.Move, from, to chess.Square) []chess.Move {
	isPawn := p.board[from].Type() == chess.Pawn
	switch {
	case isPawn && to == p.ep:
		return append(moves, chess.NewMove(from, to, chess.EnPassant))
	case isPawn && to.Rank() == promotionRank[p.side]:
		for _, t := range promotionTypes {
			moves = append(moves, chess.NewPromotion(from, to, t))
		}
		return moves
	}
	return append(moves, chess.NewMove(from, to, chess.Normal))
}

func (p *Position) appendCastling(moves []chess.Move) []chess.Move {
	for _, c := range castlingRightsInFENOrder {
		if p.castling&c.right != 0 && c.king.Color() == p.side && p.castlingPathClear(c) {
			moves = append(moves, chess.NewMove(c.kingSquare, c.kingTarget, chess.Castling))
		}
	}
	return moves
}

func (p *Position) castlingPathClear(c castlingRight) bool {
	occ, them := p.occupied(), p.colors[p.side.Other()]
	if squaresBetween(c.kingSquare, c.rookSquare)&occ != 0 {
		return false
	}
	kingPath := squaresBetween(c.kingSquare, c.kingTarget) | c.kingSquare.Bitboard() | c.kingTarget.Bitboard()
	for walk := kingPath; walk != 0; {
		if p.attackersTo(walk.PopLSB(), occ)&them != 0 {
			return false
		}
	}
	return true
}

func squaresBetween(a, b chess.Square) chess.Bitboard {
	var between chess.Bitboard
	for sq := min(a, b) + 1; sq < max(a, b); sq++ {
		between |= sq.Bitboard()
	}
	return between
}
