package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

var pawnsOnly = [chess.NoPieceType + 1]chess.Bitboard{chess.Pawn: ^chess.Bitboard(0)}

func (p *Position) IsLegal(m chess.Move) bool {
	if !p.colors[p.side].Has(m.From()) || !wellFormed(m) {
		return false
	}
	ks := p.kingSafety()
	switch m.Kind() {
	case chess.Normal:
		return p.normalLegal(m, &ks)
	case chess.Promotion:
		return p.promotionLegal(m, &ks)
	case chess.EnPassant:
		return p.enPassantLegal(m)
	case chess.Castling:
		return p.castlingLegal(m, &ks)
	}
	return false
}

func wellFormed(m chess.Move) bool {
	return m.Kind() == chess.Promotion || m == chess.NewMove(m.From(), m.To(), m.Kind())
}

func (p *Position) normalLegal(m chess.Move, ks *kingSafety) bool {
	from, to := m.From(), m.To()
	t := p.board[from].Type()
	targets := p.targets(t, from) &^ (promotionRank[p.side] & pawnsOnly[t])
	return targets.Has(to) && p.keepsKingSafe(t, from, to, ks)
}

func (p *Position) promotionLegal(m chess.Move, ks *kingSafety) bool {
	from, to := m.From(), m.To()
	t := p.board[from].Type()
	targets := p.targets(t, from) & promotionRank[p.side] & pawnsOnly[t]
	return targets.Has(to) && p.keepsKingSafe(t, from, to, ks)
}

func (p *Position) enPassantLegal(m chess.Move) bool {
	from := m.From()
	return m.To() == p.ep && p.epCapturers(p.ep).Has(from) && p.epCaptureKeepsKingSafe(from, p.ep)
}

func (p *Position) castlingLegal(m chess.Move, ks *kingSafety) bool {
	if ks.checkers != 0 {
		return false
	}
	first := castlingRightsPerColor * int(p.side)
	for i := first; i < first+castlingRightsPerColor; i++ {
		if r := &p.layout.rules[i]; r.king == m.From() && r.rook == m.To() {
			return p.castling&(1<<i) != 0 && p.castlingAllowed(r, p.occupied())
		}
	}
	return false
}

func (p *Position) targets(t chess.PieceType, from chess.Square) chess.Bitboard {
	return p.reach(t, from) &^ p.colors[p.side]
}

func (p *Position) reach(t chess.PieceType, from chess.Square) chess.Bitboard {
	occ := p.occupied()
	switch t {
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

func (p *Position) keepsKingSafe(t chess.PieceType, from, to chess.Square, ks *kingSafety) bool {
	if t == chess.King {
		return p.AttackersTo(to, p.occupied()^from.Bitboard())&p.colors[p.side.Other()] == 0
	}
	return (ks.checkMask & ks.pinRay(from)).Has(to)
}
