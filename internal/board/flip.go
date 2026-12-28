package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	rankMirror      = 56
	colourBit       = 1
	sideRightsShift = 2
	whiteRights     = WhiteKingside | WhiteQueenside
)

var flippedSquares = newFlippedSquares()

func newFlippedSquares() [chess.NoSquare + 1]chess.Square {
	var flipped [chess.NoSquare + 1]chess.Square
	for sq := range chess.NoSquare {
		flipped[sq] = sq ^ rankMirror
	}
	flipped[chess.NoSquare] = chess.NoSquare
	return flipped
}

func flippedRights(rights CastlingRights) CastlingRights {
	return rights&whiteRights<<sideRightsShift | rights>>sideRightsShift
}

func (p *Position) FlippedKey() uint64 {
	h := keys.castling[flippedRights(p.castling)] ^ keys.enPassant[flippedSquares[p.ep]] ^ sideKey(p.side.Other())
	for pc := range chess.NoPiece {
		for b := p.pieces[pc]; b != 0; {
			h ^= keys.pieces[pc^colourBit][flippedSquares[b.PopLSB()]]
		}
	}
	return h
}
