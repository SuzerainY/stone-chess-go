package eval

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type RookFiles struct {
	Open, HalfOpen int
}

func fileFill(b chess.Bitboard) chess.Bitboard {
	return northFill(southFill(b))
}

type rookFileSets struct {
	open, halfOpen chess.Bitboard
}

func rookFileSetsOf(own, enemy chess.Bitboard) rookFileSets {
	ownFiles, enemyFiles := fileFill(own), fileFill(enemy)
	return rookFileSets{open: ^(ownFiles | enemyFiles), halfOpen: enemyFiles &^ ownFiles}
}

func CountRookFiles(p *board.Position, c chess.Color) RookFiles {
	rooks := p.Pieces(chess.NewPiece(c, chess.Rook))
	files := rookFileSetsOf(p.Pieces(chess.NewPiece(c, chess.Pawn)), p.Pieces(chess.NewPiece(c.Other(), chess.Pawn)))
	return RookFiles{Open: (rooks & files.open).Count(), HalfOpen: (rooks & files.halfOpen).Count()}
}
