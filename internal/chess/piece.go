package chess

type (
	PieceType uint8
	Piece     uint8
)

const (
	NumPieceTypes = 6
	NumPieces     = NumPieceTypes * NumColors
)

const (
	Pawn PieceType = iota
	Knight
	Bishop
	Rook
	Queen
	King
	NoPieceType
)

const (
	WhitePawn Piece = iota
	BlackPawn
	WhiteKnight
	BlackKnight
	WhiteBishop
	BlackBishop
	WhiteRook
	BlackRook
	WhiteQueen
	BlackQueen
	WhiteKing
	BlackKing
	NoPiece
)

const (
	pieceTypeLetters = "pnbrqk."
	pieceLetters     = "PpNnBbRrQqKk."
	pieceTypeShift   = 1
)

func NewPiece(c Color, t PieceType) Piece {
	return Piece(t)<<pieceTypeShift | Piece(c)
}

func (p Piece) Color() Color {
	return Color(p & (NumColors - 1))
}

func (p Piece) Type() PieceType {
	return PieceType(p >> pieceTypeShift)
}

func (p Piece) String() string {
	return pieceLetters[p : p+1]
}

func (t PieceType) String() string {
	return pieceTypeLetters[t : t+1]
}
