package board

import "github.com/SuzerainY/stone-chess-go/internal/chess"

type CastlingRights uint8

const (
	WhiteKingside CastlingRights = 1 << iota
	WhiteQueenside
	BlackKingside
	BlackQueenside
	NoCastling CastlingRights = 0
)

type castlingRight struct {
	right      CastlingRights
	letter     byte
	king, rook chess.Piece
	kingSquare chess.Square
	rookSquare chess.Square
	kingTarget chess.Square
	rookTarget chess.Square
}

var castlingRightsInFENOrder = [...]castlingRight{
	{WhiteKingside, 'K', chess.WhiteKing, chess.WhiteRook, chess.E1, chess.H1, chess.G1, chess.F1},
	{WhiteQueenside, 'Q', chess.WhiteKing, chess.WhiteRook, chess.E1, chess.A1, chess.C1, chess.D1},
	{BlackKingside, 'k', chess.BlackKing, chess.BlackRook, chess.E8, chess.H8, chess.G8, chess.F8},
	{BlackQueenside, 'q', chess.BlackKing, chess.BlackRook, chess.E8, chess.A8, chess.C8, chess.D8},
}

func (p *Position) castlingAllowedByPlacement() CastlingRights {
	allowed := NoCastling
	for _, c := range castlingRightsInFENOrder {
		if p.board[c.kingSquare] == c.king && p.board[c.rookSquare] == c.rook {
			allowed |= c.right
		}
	}
	return allowed
}

type rookMove struct {
	from, to chess.Square
}

var (
	castlingRightsLost = newCastlingRightsLost()
	castlingRookMoves  = newCastlingRookMoves()
)

func newCastlingRightsLost() [chess.NumSquares]CastlingRights {
	var lost [chess.NumSquares]CastlingRights
	for _, c := range castlingRightsInFENOrder {
		lost[c.kingSquare] |= c.right
		lost[c.rookSquare] |= c.right
	}
	return lost
}

func newCastlingRookMoves() [chess.NumSquares]rookMove {
	var moves [chess.NumSquares]rookMove
	for _, c := range castlingRightsInFENOrder {
		moves[c.kingTarget] = rookMove{c.rookSquare, c.rookTarget}
	}
	return moves
}

func (p *Position) loseCastlingRights(from, to chess.Square) {
	old := p.castling
	p.castling &^= castlingRightsLost[from] | castlingRightsLost[to]
	p.hash ^= keys.castling[old] ^ keys.castling[p.castling]
}
