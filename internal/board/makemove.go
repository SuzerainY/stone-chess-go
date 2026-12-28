package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

type Undo struct {
	ringKey  uint64
	captured chess.Piece
	castling CastlingRights
	ep       chess.Square
	halfmove uint16
	fullmove uint16
}

var (
	doublePushRanks = [chess.NoPiece + 1]chess.Bitboard{
		chess.WhitePawn: chess.Rank2.Bitboard() | chess.Rank4.Bitboard(),
		chess.BlackPawn: chess.Rank7.Bitboard() | chess.Rank5.Bitboard(),
	}
	halfmoveKeptByMover    = newHalfmoveKeptByMover()
	halfmoveKeptByCaptured = newHalfmoveKeptByCaptured()
)

func newHalfmoveKeptByMover() [chess.NoPiece + 1]uint16 {
	var keep [chess.NoPiece + 1]uint16
	for pc := range chess.NoPiece + 1 {
		keep[pc] = ^uint16(0)
	}
	keep[chess.WhitePawn], keep[chess.BlackPawn] = 0, 0
	return keep
}

func newHalfmoveKeptByCaptured() [chess.NoPiece + 1]uint16 {
	var keep [chess.NoPiece + 1]uint16
	keep[chess.NoPiece] = ^uint16(0)
	return keep
}

func (p *Position) Make(m chess.Move) Undo {
	from, to := m.From(), m.To()
	moved := p.board[from]
	u := Undo{captured: p.board[to], castling: p.castling, ep: p.ep, halfmove: p.halfmove, fullmove: p.fullmove}
	u.ringKey = p.history.push(p.hash)
	switch m.Kind() {
	case chess.Normal:
		p.makeNormal(moved, u.captured, from, to)
	case chess.Promotion:
		p.makePromotion(moved, u.captured, from, to, m.Promotion())
	case chess.EnPassant:
		u.captured = p.makeEnPassant(moved, from, to)
	case chess.Castling:
		u.captured = chess.NoPiece
		p.makeCastling(moved, from, to)
	}
	p.loseCastlingRights(from, to)
	p.halfmove = saturatingAdd(p.halfmove, 1) & halfmoveKeptByMover[moved] & halfmoveKeptByCaptured[u.captured]
	p.fullmove = saturatingAdd(p.fullmove, uint16(p.side))
	p.side = p.side.Other()
	p.hash ^= keys.side ^ keys.enPassant[p.ep]
	p.ep = p.enPassantAfter(moved, from, to)
	p.hash ^= keys.enPassant[p.ep]
	return u
}

func (p *Position) makeNormal(moved, captured chess.Piece, from, to chess.Square) {
	p.remove(to)
	p.move(moved, from, to)
	p.hash ^= keys.pieces[moved][from] ^ keys.pieces[moved][to] ^ keys.pieces[captured][to]
}

func (p *Position) makePromotion(pawn, captured chess.Piece, from, to chess.Square, t chess.PieceType) {
	promoted := chess.NewPiece(p.side, t)
	p.remove(to)
	p.remove(from)
	p.put(promoted, to)
	p.hash ^= keys.pieces[pawn][from] ^ keys.pieces[promoted][to] ^ keys.pieces[captured][to]
}

func (p *Position) makeEnPassant(pawn chess.Piece, from, to chess.Square) chess.Piece {
	victim := enPassantVictim(from, to)
	captured := p.board[victim]
	p.remove(victim)
	p.move(pawn, from, to)
	p.hash ^= keys.pieces[pawn][from] ^ keys.pieces[pawn][to] ^ keys.pieces[captured][victim]
	return captured
}

func (p *Position) makeCastling(king chess.Piece, from, to chess.Square) {
	rook, r := p.board[to], p.layout.ruleFor(to)
	p.remove(from)
	p.remove(to)
	p.put(king, r.kingTarget)
	p.put(rook, r.rookTarget)
	p.hash ^= keys.pieces[king][from] ^ keys.pieces[king][r.kingTarget] ^
		keys.pieces[rook][to] ^ keys.pieces[rook][r.rookTarget]
}

func (p *Position) unmakeCastling(from, to chess.Square) {
	r := p.layout.ruleFor(to)
	king, rook := p.board[r.kingTarget], p.board[r.rookTarget]
	p.remove(r.kingTarget)
	p.remove(r.rookTarget)
	p.put(king, from)
	p.put(rook, to)
}

func saturatingAdd(clock, n uint16) uint16 {
	sum := uint32(clock) + uint32(n)
	return uint16(sum - sum>>clockBits)
}

func enPassantVictim(from, to chess.Square) chess.Square {
	return chess.NewSquare(to.File(), from.Rank())
}

func (p *Position) enPassantAfter(moved chess.Piece, from, to chess.Square) chess.Square {
	if fromTo := from.Bitboard() | to.Bitboard(); fromTo&doublePushRanks[moved] != fromTo {
		return chess.NoSquare
	}
	if passed := (from + to) / 2; p.epCaptureLegal(passed) {
		return passed
	}
	return chess.NoSquare
}

func (p *Position) Unmake(m chess.Move, u Undo) {
	from, to := m.From(), m.To()
	p.side = p.side.Other()
	switch m.Kind() {
	case chess.Normal:
		p.move(p.board[to], to, from)
		p.put(u.captured, to)
	case chess.Promotion:
		p.remove(to)
		p.put(chess.NewPiece(p.side, chess.Pawn), from)
		p.put(u.captured, to)
	case chess.EnPassant:
		p.move(p.board[to], to, from)
		p.put(u.captured, enPassantVictim(from, to))
	case chess.Castling:
		p.unmakeCastling(from, to)
	}
	p.castling, p.ep, p.halfmove, p.fullmove = u.castling, u.ep, u.halfmove, u.fullmove
	p.hash = p.history.pop(u.ringKey)
}
