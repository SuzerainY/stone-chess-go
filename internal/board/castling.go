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
}

var castlingRightsInFENOrder = [...]castlingRight{
	{WhiteKingside, 'K', chess.WhiteKing, chess.WhiteRook, chess.E1, chess.H1},
	{WhiteQueenside, 'Q', chess.WhiteKing, chess.WhiteRook, chess.E1, chess.A1},
	{BlackKingside, 'k', chess.BlackKing, chess.BlackRook, chess.E8, chess.H8},
	{BlackQueenside, 'q', chess.BlackKing, chess.BlackRook, chess.E8, chess.A8},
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
