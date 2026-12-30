package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

type pieceSet uint8

const (
	rooks pieceSet = 1 << iota
	minors
	queens
)

var pieceSets = [chess.NumPieceTypes]pieceSet{
	chess.Knight: minors, chess.Bishop: minors, chess.Rook: rooks, chess.Queen: queens,
}

func piecesOf(f *features, c chess.Color) pieceSet {
	var s pieceSet
	for t := chess.Knight; t <= chess.Queen; t++ {
		s |= pieceSets[t] * pieceSet(indicator(f.counts[c][t] > 0))
	}
	return s
}

func bothHaveOnly(f *features, s pieceSet) bool {
	return piecesOf(f, chess.White) == s && piecesOf(f, chess.Black) == s
}

func rookEnding(f *features) bool {
	return bothHaveOnly(f, rooks)
}

func minorEnding(f *features) bool {
	return bothHaveOnly(f, minors)
}

func queenEnding(f *features) bool {
	return bothHaveOnly(f, queens)
}

func rookAndMinorEnding(f *features) bool {
	return f.phase <= endgamePhase && bothHaveOnly(f, rooks|minors)
}
