package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

func (p *Position) MakeNull() Undo {
	u := Undo{captured: chess.NoPiece, castling: p.castling, ep: p.ep, halfmove: p.halfmove, fullmove: p.fullmove}
	u.ringKey = p.history.push(p.hash)
	p.hash ^= keys.side ^ keys.enPassant[p.ep]
	p.ep = chess.NoSquare
	p.halfmove = 0
	p.fullmove = saturatingAdd(p.fullmove, uint16(p.side))
	p.side = p.side.Other()
	return u
}

func (p *Position) UnmakeNull(u Undo) {
	p.side = p.side.Other()
	p.ep, p.halfmove, p.fullmove = u.ep, u.halfmove, u.fullmove
	p.hash = p.history.pop(u.ringKey)
}
