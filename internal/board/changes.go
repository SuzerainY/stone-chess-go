package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

type PieceSquare struct {
	Piece  chess.Piece
	Square chess.Square
}

type Changes struct {
	Removed [2]PieceSquare
	Added   [2]PieceSquare
}

const (
	pieceBits    chess.Piece  = 0x0f
	squareBits   chess.Square = 0x3f
	rankBits     chess.Square = 0x38
	noSquareBits chess.Square = 0x7f
)

type kindChanges struct {
	victimRank chess.Square
	castled    chess.Square
	promoted   chess.Piece
	rook       chess.Piece
	rookSquare chess.Square
}

var changesByKind = [chess.NumMoveKinds]kindChanges{
	chess.Normal:    {},
	chess.Promotion: {promoted: pieceBits},
	chess.EnPassant: {victimRank: rankBits},
	chess.Castling:  {castled: squareBits, rook: pieceBits, rookSquare: noSquareBits},
}

func (p *Position) Changes(m chess.Move) Changes {
	from, to := m.From(), m.To()
	k := &changesByKind[m.Kind()]
	moved := p.board[from]
	victim := to&^k.victimRank | from&k.victimRank
	landed := moved ^ (moved^chess.NewPiece(p.side, m.Promotion()))&k.promoted
	r := p.layout.ruleFor(to)
	rook := chess.NoPiece ^ (chess.NoPiece^p.board[to])&k.rook
	return Changes{
		Removed: [2]PieceSquare{{moved, from}, {p.board[victim], victim}},
		Added: [2]PieceSquare{
			{landed, to ^ (to^r.kingTarget)&k.castled},
			{rook, chess.NoSquare ^ (chess.NoSquare^r.rookTarget)&k.rookSquare},
		},
	}
}
