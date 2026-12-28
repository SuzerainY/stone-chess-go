package board

import (
	"math/bits"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type CastlingRights uint8

const (
	WhiteKingside CastlingRights = 1 << iota
	WhiteQueenside
	BlackKingside
	BlackQueenside
	NoCastling CastlingRights = 0
)

const (
	numCastlingRights = 4
	castlingIndexMask = numCastlingRights - 1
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

var castlingRightsInFENOrder = [numCastlingRights]castlingRight{
	{WhiteKingside, 'K', chess.WhiteKing, chess.WhiteRook, chess.E1, chess.H1, chess.G1, chess.F1},
	{WhiteQueenside, 'Q', chess.WhiteKing, chess.WhiteRook, chess.E1, chess.A1, chess.C1, chess.D1},
	{BlackKingside, 'k', chess.BlackKing, chess.BlackRook, chess.E8, chess.H8, chess.G8, chess.F8},
	{BlackQueenside, 'q', chess.BlackKing, chess.BlackRook, chess.E8, chess.A8, chess.C8, chess.D8},
}

type castlingRule struct {
	king, rook             chess.Square
	kingTarget, rookTarget chess.Square
	mustBeEmpty            chess.Bitboard
	kingPath               chess.Bitboard
}

type castlingLayout struct {
	rules [numCastlingRights]castlingRule
	lost  [chess.NumSquares]CastlingRights
}

var standardLayout = newCastlingLayout(castlingRightsInFENOrder)

func newCastlingLayout(rights [numCastlingRights]castlingRight) castlingLayout {
	var l castlingLayout
	for i, c := range rights {
		l.rules[i] = newCastlingRule(c.kingSquare, c.rookSquare, c.kingTarget, c.rookTarget)
		l.lost[c.kingSquare] |= c.right
		l.lost[c.rookSquare] |= c.right
	}
	return l
}

func newCastlingRule(king, rook, kingTarget, rookTarget chess.Square) castlingRule {
	kingPath := chess.Between(king, kingTarget) | kingTarget.Bitboard()
	rookPath := chess.Between(rook, rookTarget) | rookTarget.Bitboard()
	return castlingRule{
		king: king, rook: rook, kingTarget: kingTarget, rookTarget: rookTarget,
		mustBeEmpty: (kingPath | rookPath) &^ (king.Bitboard() | rook.Bitboard()),
		kingPath:    kingPath,
	}
}

func (l *castlingLayout) ruleFor(rook chess.Square) *castlingRule {
	return &l.rules[bits.TrailingZeros8(uint8(l.lost[rook]))&castlingIndexMask]
}

func (p *Position) castlingAllowedByPlacement() CastlingRights {
	allowed := NoCastling
	for i, c := range castlingRightsInFENOrder {
		r := &p.layout.rules[i]
		if p.board[r.king] == c.king && p.board[r.rook] == c.rook {
			allowed |= c.right
		}
	}
	return allowed
}

func (p *Position) loseCastlingRights(from, to chess.Square) {
	old := p.castling
	p.castling &^= p.layout.lost[from] | p.layout.lost[to]
	p.hash ^= keys.castling[old] ^ keys.castling[p.castling]
}
