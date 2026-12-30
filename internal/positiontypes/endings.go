package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

type pieceSet uint8

const (
	rooks pieceSet = 1 << iota
	minors
	queens
)

const numPieceSets = queens << 1

var (
	pieceSets = [chess.NumPieceTypes]pieceSet{
		chess.Knight: minors, chess.Bishop: minors, chess.Rook: rooks, chess.Queen: queens,
	}
	onlyFacts = [numPieceSets]fact{
		rooks: onlyRooks, minors: onlyMinors, queens: onlyQueens, rooks | minors: onlyRooksAndMinors,
	}
)

func piecesOf(f *features, c chess.Color) pieceSet {
	var s pieceSet
	for t := chess.Knight; t <= chess.Queen; t++ {
		s |= pieceSets[t] * pieceSet(indicator(f.counts[c][t] > 0))
	}
	return s
}

func hasOnly(f *features, e *evidence, c chess.Color, s pieceSet) bool {
	e.open(c)
	return e.close(e.holds(onlyFacts[s], piecesOf(f, c) == s))
}

func bothHaveOnly(f *features, e *evidence, s pieceSet) bool {
	white, black := hasOnly(f, e, chess.White, s), hasOnly(f, e, chess.Black, s)
	return white && black
}

func rookEnding(f *features, e *evidence) bool {
	return bothHaveOnly(f, e, rooks)
}

func minorEnding(f *features, e *evidence) bool {
	return bothHaveOnly(f, e, minors)
}

func queenEnding(f *features, e *evidence) bool {
	return bothHaveOnly(f, e, queens)
}

func rookAndMinorEnding(f *features, e *evidence) bool {
	return e.atMost(phaseMeasure, f.phase, endgamePhase) && bothHaveOnly(f, e, rooks|minors)
}
