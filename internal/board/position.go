package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

type Position struct {
	pieces   [chess.NoPiece + 1]chess.Bitboard
	colors   [chess.NumColors]chess.Bitboard
	board    [chess.NumSquares]chess.Piece
	hash     uint64
	side     chess.Color
	castling CastlingRights
	ep       chess.Square
	halfmove uint16
	fullmove uint16
	layout   castlingLayout
	history  keyRing
}

var occupancyMask = newOccupancyMask()

func newOccupancyMask() [chess.NoPiece + 1]chess.Bitboard {
	var masks [chess.NoPiece + 1]chess.Bitboard
	for pc := range chess.NoPiece {
		masks[pc] = ^chess.Bitboard(0)
	}
	return masks
}

func emptyPosition() Position {
	p := Position{ep: chess.NoSquare, fullmove: 1, layout: standardLayout}
	for sq := range chess.NoSquare {
		p.board[sq] = chess.NoPiece
	}
	return p
}

func (p *Position) put(pc chess.Piece, sq chess.Square) {
	b := sq.Bitboard() & occupancyMask[pc]
	p.pieces[pc] |= b
	p.colors[pc.Color()] |= b
	p.board[sq] = pc
}

func (p *Position) remove(sq chess.Square) {
	pc := p.board[sq]
	b := sq.Bitboard()
	p.pieces[pc] &^= b
	p.colors[pc.Color()] &^= b
	p.board[sq] = chess.NoPiece
}

func (p *Position) move(pc chess.Piece, from, to chess.Square) {
	b := from.Bitboard() | to.Bitboard()
	p.pieces[pc] ^= b
	p.colors[pc.Color()] ^= b
	p.board[from] = chess.NoPiece
	p.board[to] = pc
}

func (p *Position) occupied() chess.Bitboard {
	return p.colors[chess.White] | p.colors[chess.Black]
}

func (p *Position) Pieces(pc chess.Piece) chess.Bitboard {
	return p.pieces[pc]
}

func (p *Position) Side() chess.Color {
	return p.side
}

func (p *Position) Occupancy(c chess.Color) chess.Bitboard {
	return p.colors[c]
}

func (p *Position) PieceOn(sq chess.Square) chess.Piece {
	return p.board[sq]
}

func (p *Position) Halfmove() int {
	return int(p.halfmove)
}

func (p *Position) Castling() CastlingRights {
	return p.castling
}
