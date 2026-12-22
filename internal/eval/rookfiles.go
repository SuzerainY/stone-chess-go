package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

type RookFile uint8

const (
	OpenFile RookFile = iota
	HalfOpenFile
	NumRookFiles
)

type RookFiles [NumRookFiles]int

var (
	rookFileNames   = [NumRookFiles]string{OpenFile: "open", HalfOpenFile: "half-open"}
	rookFileWeights = [numPlacedHalves][NumRookFiles]weight{
		middlegame: {OpenFile: rookOpenMG, HalfOpenFile: rookHalfOpenMG},
		endgame:    {OpenFile: rookOpenEG, HalfOpenFile: rookHalfOpenEG},
	}
	rookFileValues = newRookFileValues(&weights)
)

func (f RookFile) String() string {
	return rookFileNames[f]
}

func fileFill(b chess.Bitboard) chess.Bitboard {
	return northFill(southFill(b))
}

type rookFileSets struct {
	open, halfOpen chess.Bitboard
}

func rookFileSetsOf(ownFiles, enemyFiles chess.Bitboard) rookFileSets {
	return rookFileSets{open: ^(ownFiles | enemyFiles), halfOpen: enemyFiles &^ ownFiles}
}

func (s rookFileSets) counts(rooks chess.Bitboard) RookFiles {
	return RookFiles{OpenFile: (rooks & s.open).Count(), HalfOpenFile: (rooks & s.halfOpen).Count()}
}

func newRookFileValues(w *Weights) [NumRookFiles]packedScore {
	var v [NumRookFiles]packedScore
	for f := range NumRookFiles {
		v[f] = pack(w[rookFileWeights[middlegame][f]], w[rookFileWeights[endgame][f]])
	}
	return v
}

func rookFiles(p *board.Position) packedScore {
	whiteFiles, blackFiles := fileFill(p.Pieces(chess.WhitePawn)), fileFill(p.Pieces(chess.BlackPawn))
	white, black := rookFileSetsOf(whiteFiles, blackFiles), rookFileSetsOf(blackFiles, whiteFiles)
	whiteRooks, blackRooks := p.Pieces(chess.WhiteRook), p.Pieces(chess.BlackRook)
	v := &rookFileValues
	return countDifference(whiteRooks&white.open, blackRooks&black.open)*v[OpenFile] +
		countDifference(whiteRooks&white.halfOpen, blackRooks&black.halfOpen)*v[HalfOpenFile]
}

func CountRookFiles(p *board.Position, c chess.Color) RookFiles {
	own, enemy := p.Pieces(chess.NewPiece(c, chess.Pawn)), p.Pieces(chess.NewPiece(c.Other(), chess.Pawn))
	return rookFileSetsOf(fileFill(own), fileFill(enemy)).counts(p.Pieces(chess.NewPiece(c, chess.Rook)))
}
