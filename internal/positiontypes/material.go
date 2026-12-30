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
	return e.exactly(phaseInFull, f.phase, 0)
}

func phaseEndgame(f *features, e *evidence) bool {
	return e.within(phaseInFull, f.phase, 1, endgamePhase)
}

func phaseLateMiddlegame(f *features, e *evidence) bool {
	return e.within(phaseInFull, f.phase, endgamePhase+1, lateMiddlePhase)
}

func phaseMiddlegame(f *features, e *evidence) bool {
	return e.within(phaseInFull, f.phase, lateMiddlePhase+1, maxPhase)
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

func sideAhead(f *features, e *evidence) bool {
	return e.holds(f.ahead(), true)
}

func materialLevel(f *features, e *evidence) bool {
	return e.apart(pointsInFull, &f.material, NoMin, edge-1) && sideAhead(f, e)
}

func materialEdge2(f *features, e *evidence) bool {
	return e.apart(pointsInFull, &f.material, edge, edge) && sideAhead(f, e)
}

func materialEdge3Plus(f *features, e *evidence) bool {
	return e.apart(pointsInFull, &f.material, pieceEdge, NoMax) && sideAhead(f, e)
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
	return e.apart(pointsMeasure, &f.material, edge, NoMax) && sideAhead(f, e) &&
		e.atMost(pawnsOfTheSideAhead, f.counts[f.stronger()][chess.Pawn], mostPawnsToWinWith)
}

func extraPieceEnding(f *features, e *evidence) bool {
	return endgameWithoutQueens(f, e) &&
		e.apart(piecePoints, &f.pieces, pieceEdge, NoMax)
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

func (pt *imbalance) splitMatches(f *features, e *evidence, c chess.Color) bool {
	return !pt.split ||
		e.lessOther(knightsMeasure, c, &f.sides[chess.Knight], pt.knights, pt.knights) &&
			e.lessOther(bishopsMeasure, c, &f.sides[chess.Bishop], pt.bishops, pt.bishops)
}

func surplusMarked(f *features, e *evidence) bool {
	for t := chess.Knight; t <= chess.Queen; t++ {
		counts := &f.sides[t]
		more := chess.Color(indicator(counts[chess.Black] > counts[chess.White]))
		e.mark(pieceRoles[more][t], f.boards[more][t]*chess.Bitboard(indicator(counts[more] != counts[more.Other()])))
	}
	return true
}

func (pt *imbalance) matchesFor(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	return e.close(e.lessOther(queensMeasure, c, &f.sides[chess.Queen], pt.queens, pt.queens) &&
		e.lessOther(rooksMeasure, c, &f.sides[chess.Rook], pt.rooks, pt.rooks) &&
		e.lessOther(minorsMeasure, c, &f.minors, pt.minors, pt.minors) && pt.splitMatches(f, e, c) &&
		e.lessOther(pawnsMeasure, c, &f.sides[chess.Pawn], pt.pawnsLow, pt.pawnsHigh) && surplusMarked(f, e))
}

func imbalanceRule(pattern *imbalance) func(*features, *evidence) bool {
	return func(f *features, e *evidence) bool {
		return eitherSide(f, e, pattern.matchesFor)
	}
}
