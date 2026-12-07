package board

import "github.com/SuzerainY/stone-chess-go/internal/chess"

func (p *Position) InCheck() bool {
	return p.checkers(p.side) != 0
}

func (p *Position) checkers(c chess.Color) chess.Bitboard {
	king := p.pieces[chess.NewPiece(c, chess.King)].LSB()
	return p.attackersTo(king, p.occupied()) & p.colors[c.Other()]
}
