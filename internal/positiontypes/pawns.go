package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	spaceRank      = chess.Rank5
	spacePawns     = 2
	symmetricPawns = 4
	majority       = 1
	doubled        = 2
	passerRank     = chess.Rank6
	seventhRank    = chess.Rank7
	backRank       = chess.Rank8
	lockedFiles    = 2
	maxEmptyFiles  = 1
)

var (
	centralFiles = chess.FileD.Bitboard() | chess.FileE.Bitboard()
	centralFirst = centralFiles & chess.Rank1.Bitboard()
	spaceFiles   = files(chess.FileC, chess.FileF)
	queenside    = files(chess.FileA, chess.FileD)
	kingside     = files(chess.FileE, chess.FileH)
	spaceRanks   = [chess.NumColors]chess.Bitboard{
		chess.White: relativeRanks(chess.White, spaceRank, backRank),
		chess.Black: relativeRanks(chess.Black, spaceRank, backRank),
	}
	passerRanks = [chess.NumColors]chess.Bitboard{
		chess.White: relativeRanks(chess.White, passerRank, seventhRank),
		chess.Black: relativeRanks(chess.Black, passerRank, seventhRank),
	}
	seventhRanks = [chess.NumColors]chess.Bitboard{
		chess.White: relativeRanks(chess.White, seventhRank, seventhRank),
		chess.Black: relativeRanks(chess.Black, seventhRank, seventhRank),
	}
)

func jammedFiles(f *features) chess.Bitboard {
	return filesOf(rams(f))
}

func rams(f *features) chess.Bitboard {
	return f.pawns(chess.White) & f.pawns(chess.Black).Shift(chess.South) & spaceFiles
}

func lockedCenter(f *features, e *evidence) bool {
	jammed, pawnFiles := jammedFiles(f), filesOf(f.allPawns())
	e.mark(ramRole, rams(f)|rams(f).Shift(chess.North))
	return e.atLeast(filesWithARam, jammed.Count(), lockedFiles) &&
		e.atLeast(centralFilesWithARam, (jammed&centralFirst).Count(), 1) &&
		e.exactly(centralFilesWithPawns, (pawnFiles&centralFirst).Count(), centralFirst.Count()) &&
		e.atMost(emptyFiles, chess.NumFiles-pawnFiles.Count(), maxEmptyFiles)
}

func openCenter(f *features, e *evidence) bool {
	return e.exactly(centralPawns, (f.allPawns()&centralFiles).Count(), 0) && piecesOn(f, e)
}

func isolatedQueenPawnOf(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	own := f.pawns(c)
	queenPawns := e.mark(pawnRole, own&chess.FileD.Bitboard())
	return e.close(e.atLeast(dPawns, queenPawns.Count(), 1) &&
		e.exactly(pawnsOnCAndE, (own&adjacentFiles[chess.FileD]).Count(), 0))
}

func isolatedQueenPawn(f *features, e *evidence) bool {
	return piecesOn(f, e) && eitherSide(f, e, isolatedQueenPawnOf)
}

func isBackward(f *features, e *evidence, c chess.Color, sq chess.Square) bool {
	own, enemy := f.pawns(c), f.pawns(c.Other())
	e.mark(pawnRole, sq.Bitboard())
	neighbors := e.mark(neighborRole, own&adjacentFiles[sq.File()])
	stop := e.mark(stopRole, sq.Bitboard().Shift(forwardSteps[c]))
	attackers := e.mark(attackerRole, enemy&pawnAttacks(c, stop))
	return e.atLeast(adjacentPawns, neighbors.Count(), 1) &&
		e.exactly(adjacentPawnsNotAhead, (neighbors&^ahead[c][sq]).Count(), 0) &&
		e.atLeast(stopAttackers, attackers.Count(), 1) &&
		e.exactly(enemyPawnsOnTheFile, (enemy&sq.File().Bitboard()).Count(), 0)
}

func backwardPawnOf(f *features, e *evidence, c chess.Color) bool {
	found := false
	for b := f.pawns(c); b != 0; {
		e.open(c)
		found = e.close(isBackward(f, e, c, b.PopLSB())) || found
	}
	return found
}

func backwardPawn(f *features, e *evidence) bool {
	return eitherSide(f, e, backwardPawnOf)
}

func doubledIsolatedOn(f *features, e *evidence, c chess.Color, file chess.File) bool {
	own := f.pawns(c)
	stacked := e.mark(pawnRole, own&file.Bitboard())
	return e.atLeast(pawnsOnTheFile, stacked.Count(), doubled) &&
		e.exactly(pawnsOnAdjacentFiles, (own&adjacentFiles[file]).Count(), 0)
}

func doubledIsolatedOf(f *features, e *evidence, c chess.Color) bool {
	found := false
	for file := range chess.File(chess.NumFiles) {
		e.open(c)
		found = e.close(doubledIsolatedOn(f, e, c, file)) || found
	}
	return found
}

func doubledIsolated(f *features, e *evidence) bool {
	return eitherSide(f, e, doubledIsolatedOf)
}

func advancedCenter(f *features, c chess.Color) chess.Bitboard {
	return f.pawns(c) & spaceFiles & spaceRanks[c]
}

func spaceEdgeOf(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	advanced := e.mark(pawnRole, advancedCenter(f, c))
	return e.close(e.atLeast(advancedCenterPawns, advanced.Count(), spacePawns) &&
		e.exactly(opponentAdvancedCenterPawns, advancedCenter(f, c.Other()).Count(), 0))
}

func spaceEdge(f *features, e *evidence) bool {
	return piecesOn(f, e) && eitherSide(f, e, spaceEdgeOf)
}

func enoughPawns(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	return e.close(e.atLeast(pawnsMeasure, f.pawns(c).Count(), symmetricPawns))
}

func symmetricPawnFiles(f *features, e *evidence) bool {
	white, black := f.pawns(chess.White), f.pawns(chess.Black)
	unequal := 0
	for file := range chess.File(chess.NumFiles) {
		unequal += indicator((white & file.Bitboard()).Count() != (black & file.Bitboard()).Count())
	}
	return e.exactly(filesWithUnequalPawns, unequal, 0) && bothSides(f, e, enoughPawns)
}

func majorityOn(f *features, c chess.Color, wing chess.Bitboard) int {
	return (f.pawns(c) & wing).Count() - (f.pawns(c.Other()) & wing).Count()
}

func oppositeMajoritiesFor(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	e.mark(queensideRole, f.allPawns()&queenside)
	e.mark(kingsideRole, f.allPawns()&kingside)
	return e.close(e.exactly(queensideMajority, majorityOn(f, c, queenside), majority) &&
		e.exactly(opponentKingsideMajority, majorityOn(f, c.Other(), kingside), majority))
}

func oppositeMajorities(f *features, e *evidence) bool {
	return eitherSide(f, e, oppositeMajoritiesFor)
}

func isPassed(f *features, e *evidence, c chess.Color, sq chess.Square) bool {
	e.mark(pawnRole, sq.Bitboard())
	return e.exactly(enemyPawnsInFront, (f.pawns(c.Other()) & (forward[c][sq] | ahead[c][sq])).Count(), 0)
}

func advancedPasserOf(f *features, e *evidence, c chess.Color) bool {
	found := false
	for b := f.pawns(c) & passerRanks[c]; b != 0; {
		e.open(c)
		found = e.close(isPassed(f, e, c, b.PopLSB())) || found
	}
	return found
}

func advancedPasser(f *features, e *evidence) bool {
	return piecesOn(f, e) && eitherSide(f, e, advancedPasserOf)
}

func pawnOnSeventhOf(f *features, e *evidence, c chess.Color) bool {
	e.open(c)
	seventh := e.mark(pawnRole, f.pawns(c)&seventhRanks[c])
	return e.close(e.atLeast(pawnsOnTheSeventh, seventh.Count(), 1))
}

func pawnOnSeventh(f *features, e *evidence) bool {
	return eitherSide(f, e, pawnOnSeventhOf)
}

func pawnAttacks(c chess.Color, pawns chess.Bitboard) chess.Bitboard {
	step := pawns.Shift(forwardSteps[c])
	return step.Shift(chess.East) | step.Shift(chess.West)
}
