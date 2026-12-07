package board

import "github.com/SuzerainY/stone-chess-go/internal/chess"

type CastlingRights uint8

type Position struct {
	pieces   [chess.NumPieces]chess.Bitboard
	colors   [chess.NumColors]chess.Bitboard
	board    [chess.NumSquares]chess.Piece
	side     chess.Color
	castling CastlingRights
	ep       chess.Square
	halfmove uint16
	fullmove uint16
}

func emptyPosition() Position {
	p := Position{ep: chess.NoSquare, fullmove: 1}
	for sq := range chess.NoSquare {
		p.board[sq] = chess.NoPiece
	}
	return p
}

func (p *Position) put(pc chess.Piece, sq chess.Square) {
	b := sq.Bitboard()
	p.pieces[pc] |= b
	p.colors[pc.Color()] |= b
	p.board[sq] = pc
}

func (p *Position) occupied() chess.Bitboard {
	return p.colors[chess.White] | p.colors[chess.Black]
}
