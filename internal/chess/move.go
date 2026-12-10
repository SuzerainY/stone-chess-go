package chess

type (
	Move     uint16
	MoveKind uint8
)

const NumMoveKinds = 4

const (
	Normal MoveKind = iota
	Promotion
	EnPassant
	Castling
)

const (
	toShift        = 6
	kindShift      = 12
	promotionShift = 14
	squareMask     = NumSquares - 1
	kindMask       = NumMoveKinds - 1
)

func NewMove(from, to Square, kind MoveKind) Move {
	return Move(from) | Move(to)<<toShift | Move(kind)<<kindShift
}

func NewPromotion(from, to Square, promoted PieceType) Move {
	return NewMove(from, to, Promotion) | Move(promoted-Knight)<<promotionShift
}

func (m Move) From() Square {
	return Square(m & squareMask)
}

func (m Move) To() Square {
	return Square(m >> toShift & squareMask)
}

func (m Move) Kind() MoveKind {
	return MoveKind(m >> kindShift & kindMask)
}

func (m Move) Promotion() PieceType {
	return Knight + PieceType(m>>promotionShift)
}

func (m Move) String() string {
	return m.From().String() + m.uciTarget().String() + m.promotionSuffix()
}

func (m Move) uciTarget() Square {
	if m.Kind() != Castling {
		return m.To()
	}
	return NewSquare(castlingKingFile(m.From(), m.To()), m.From().Rank())
}

func castlingKingFile(king, rook Square) File {
	if rook > king {
		return FileG
	}
	return FileC
}

func (m Move) promotionSuffix() string {
	if m.Kind() != Promotion {
		return ""
	}
	return m.Promotion().String()
}
