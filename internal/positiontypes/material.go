package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	endgamePhase       = 8
	lateMiddlePhase    = 16
	piecesOnPhase      = 9
	fewMen             = 5
	someMen            = 7
	edge               = 2
	pieceEdge          = 3
	mostPawnsToWinWith = 1
)

type imbalance struct {
	queens, rooks, minors int
	split                 bool
	knights, bishops      int
	pawnsLow, pawnsHigh   int
}

var (
	queenVsTwoRooks       = imbalance{queens: 1, rooks: -2, pawnsLow: -1, pawnsHigh: 1}
	rookVsBishopAndKnight = imbalance{
		rooks: 1, minors: -2, split: true, knights: -1, bishops: -1, pawnsLow: -1, pawnsHigh: 1,
	}
	exchange           = imbalance{rooks: 1, minors: -1, pawnsLow: -2}
	queenVsThreeMinors = imbalance{queens: 1, minors: -3, pawnsLow: -1, pawnsHigh: 1}
	pieceForPawns      = imbalance{minors: 1, pawnsLow: -3, pawnsHigh: -2}
)

func phasePawnEnding(f *features, e *evidence) bool {
	return e.exactly(phaseMeasure, f.phase, 0)
}

func phaseEndgame(f *features, e *evidence) bool {
	return e.within(phaseMeasure, f.phase, 1, endgamePhase)
}

func phaseLateMiddlegame(f *features, e *evidence) bool {
	return e.within(phaseMeasure, f.phase, endgamePhase+1, lateMiddlePhase)
}

func phaseMiddlegame(f *features, e *evidence) bool {
	return e.within(phaseMeasure, f.phase, lateMiddlePhase+1, maxPhase)
}

func men2To5(f *features, e *evidence) bool {
	return e.atMost(menMeasure, f.men, fewMen)
}

func men6To7(f *features, e *evidence) bool {
	return e.within(menMeasure, f.men, fewMen+1, someMen)
}

func men8Plus(f *features, e *evidence) bool {
	return e.atLeast(menMeasure, f.men, someMen+1)
}

func materialLevel(f *features, e *evidence) bool {
	return e.atMost(materialDifference, f.materialEdge(), edge-1)
}

func materialEdge2(f *features, e *evidence) bool {
	return e.exactly(materialDifference, f.materialEdge(), edge)
}

func materialEdge3Plus(f *features, e *evidence) bool {
	return e.atLeast(materialDifference, f.materialEdge(), pieceEdge)
}

func queensOff(f *features, e *evidence) bool {
	return e.exactly(queensMeasure, f.queens(), 0) && e.atLeast(phaseMeasure, f.phase, 1)
}

func piecesOn(f *features, e *evidence) bool {
	return e.atLeast(phaseMeasure, f.phase, piecesOnPhase)
}

func endgameWithoutQueens(f *features, e *evidence) bool {
	return e.atMost(phaseMeasure, f.phase, endgamePhase) && e.exactly(queensMeasure, f.queens(), 0)
}

func edgeFewPawns(f *features, e *evidence) bool {
	return e.atLeast(materialDifference, f.materialEdge(), edge) &&
		e.atMost(pawnsOfTheSideAhead, f.counts[f.stronger()][chess.Pawn], mostPawnsToWinWith)
}

func extraPieceEnding(f *features, e *evidence) bool {
	return endgameWithoutQueens(f, e) &&
		e.atLeast(pieceDifference, abs(f.pieces[chess.White]-f.pieces[chess.Black]), pieceEdge)
}

func bishopPair(f *features, c chess.Color) bool {
	bishops := f.boards[c][chess.Bishop]
	return bishops&lightSquares != 0 && bishops&^lightSquares != 0
}

func bishopPairEdgeOf(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	e.mark(bishopRole, f.boards[c][chess.Bishop])
	return e.close(e.holds(hasBishopPair, bishopPair(f, c)) && e.holds(lacksBishopPair, !bishopPair(f, c.Other())))
}

func bishopPairEdge(f *features, e *evidence) bool {
	return eitherSide(f, e, bishopPairEdgeOf)
}

func oneBishop(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	bishops := e.mark(bishopRole, f.boards[c][chess.Bishop])
	return e.close(e.exactly(bishopsMeasure, bishops.Count(), 1))
}

func oppositeBishops(f *features, e *evidence) bool {
	white, black := f.boards[chess.White][chess.Bishop], f.boards[chess.Black][chess.Bishop]
	return bothSides(f, e, oneBishop) &&
		e.holds(bishopsOnOppositeColors, (white&lightSquares == 0) != (black&lightSquares == 0))
}

func (pt *imbalance) splitMatches(e *evidence, knights, bishops int) bool {
	return !pt.split ||
		e.exactly(knightDifference, knights, pt.knights) && e.exactly(bishopDifference, bishops, pt.bishops)
}

func (pt *imbalance) matchesFor(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	us, them := &f.counts[c], &f.counts[c.Other()]
	knights, bishops := us[chess.Knight]-them[chess.Knight], us[chess.Bishop]-them[chess.Bishop]
	return e.close(e.exactly(queenDifference, us[chess.Queen]-them[chess.Queen], pt.queens) &&
		e.exactly(rookDifference, us[chess.Rook]-them[chess.Rook], pt.rooks) &&
		e.exactly(minorDifference, knights+bishops, pt.minors) && pt.splitMatches(e, knights, bishops) &&
		e.within(pawnDifference, us[chess.Pawn]-them[chess.Pawn], pt.pawnsLow, pt.pawnsHigh))
}

func imbalanceRule(pattern *imbalance) func(*features, *evidence) bool {
	return func(f *features, e *evidence) bool {
		return eitherSide(f, e, pattern.matchesFor)
	}
}
