package board

import "github.com/SuzerainY/stone-chess-go/internal/chess"

func (p *Position) InCheck() bool {
	return p.checkers(p.side) != 0
}

func (p *Position) checkers(c chess.Color) chess.Bitboard {
	king := p.pieces[chess.NewPiece(c, chess.King)].LSB()
	return p.AttackersTo(king, p.occupied()) & p.colors[c.Other()]
}

type Checks struct {
	king    chess.Square
	shields chess.Bitboard
	from    [chess.NoPieceType + 1]chess.Bitboard
}

func (p *Position) Checks() Checks {
	us, them := p.side, p.side.Other()
	king := p.pieces[chess.NewPiece(them, chess.King)].LSB()
	occ := p.occupied()
	diagonal, straight := chess.BishopAttacks(king, occ), chess.RookAttacks(king, occ)
	return Checks{
		king:    king,
		shields: soleBlockers(king, p.snipers(king, us, p.colors[them]), occ),
		from: [chess.NoPieceType + 1]chess.Bitboard{
			chess.Pawn:   chess.PawnAttacks(them, king),
			chess.Knight: chess.KnightAttacks(king),
			chess.Bishop: diagonal,
			chess.Rook:   straight,
			chess.Queen:  diagonal | straight,
		},
	}
}

func (p *Position) QuietMoveChecks(m chess.Move, c *Checks) bool {
	if m.Kind() == chess.Castling {
		return p.castlingChecks(m)
	}
	from, to := m.From(), m.To().Bitboard()
	return c.from[p.board[from].Type()]&to != 0 || c.shields.Has(from) && chess.Line(c.king, from)&to == 0
}

func (p *Position) castlingChecks(m chess.Move) bool {
	u := p.Make(m)
	checks := p.InCheck()
	p.Unmake(m, u)
	return checks
}
