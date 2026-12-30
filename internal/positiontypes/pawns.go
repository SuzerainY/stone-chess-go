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
	return filesOf(f.pawns(chess.White) & f.pawns(chess.Black).Shift(chess.South) & spaceFiles)
}

func lockedCenter(f *features) bool {
	jammed, pawnFiles := jammedFiles(f), filesOf(f.allPawns())
	return jammed.Count() >= lockedFiles && jammed&centralFirst != 0 &&
		pawnFiles&centralFirst == centralFirst && chess.NumFiles-pawnFiles.Count() <= maxEmptyFiles
}

func openCenter(f *features) bool {
	return f.allPawns()&centralFiles == 0 && piecesOn(f)
}

func isolatedQueenPawnOf(f *features, c chess.Color) bool {
	own := f.pawns(c)
	return own&chess.FileD.Bitboard() != 0 && own&adjacentFiles[chess.FileD] == 0
}

func isolatedQueenPawn(f *features) bool {
	return piecesOn(f) && eitherSide(f, isolatedQueenPawnOf)
}

func isBackward(f *features, c chess.Color, sq chess.Square) bool {
	own, enemy := f.pawns(c), f.pawns(c.Other())
	neighbors := own & adjacentFiles[sq.File()]
	stop := sq.Bitboard().Shift(forwardSteps[c])
	return neighbors != 0 && neighbors&^ahead[c][sq] == 0 &&
		pawnAttacks(c.Other(), enemy)&stop != 0 && enemy&sq.File().Bitboard() == 0
}

func backwardPawnOf(f *features, c chess.Color) bool {
	for b := f.pawns(c); b != 0; {
		if isBackward(f, c, b.PopLSB()) {
			return true
		}
	}
	return false
}

func backwardPawn(f *features) bool {
	return eitherSide(f, backwardPawnOf)
}

func doubledIsolatedOf(f *features, c chess.Color) bool {
	own := f.pawns(c)
	for file := range chess.File(chess.NumFiles) {
		if (own&file.Bitboard()).Count() >= doubled && own&adjacentFiles[file] == 0 {
			return true
		}
	}
	return false
}

func doubledIsolated(f *features) bool {
	return eitherSide(f, doubledIsolatedOf)
}

func advancedCenter(f *features, c chess.Color) chess.Bitboard {
	return f.pawns(c) & spaceFiles & spaceRanks[c]
}

func spaceEdgeOf(f *features, c chess.Color) bool {
	return advancedCenter(f, c).Count() >= spacePawns && advancedCenter(f, c.Other()) == 0
}

func spaceEdge(f *features) bool {
	return piecesOn(f) && eitherSide(f, spaceEdgeOf)
}

func symmetricPawnFiles(f *features) bool {
	white, black := f.pawns(chess.White), f.pawns(chess.Black)
	for file := range chess.File(chess.NumFiles) {
		if (white & file.Bitboard()).Count() != (black & file.Bitboard()).Count() {
			return false
		}
	}
	return white.Count() >= symmetricPawns && black.Count() >= symmetricPawns
}

func majorityOn(f *features, c chess.Color, wing chess.Bitboard) int {
	return (f.pawns(c) & wing).Count() - (f.pawns(c.Other()) & wing).Count()
}

func oppositeMajoritiesFor(f *features, c chess.Color) bool {
	return majorityOn(f, c, queenside) == majority && majorityOn(f, c.Other(), kingside) == majority
}

func oppositeMajorities(f *features) bool {
	return eitherSide(f, oppositeMajoritiesFor)
}

func isPassed(f *features, c chess.Color, sq chess.Square) bool {
	return f.pawns(c.Other())&(forward[c][sq]|ahead[c][sq]) == 0
}

func advancedPasserOf(f *features, c chess.Color) bool {
	for b := f.pawns(c) & passerRanks[c]; b != 0; {
		if isPassed(f, c, b.PopLSB()) {
			return true
		}
	}
	return false
}

func advancedPasser(f *features) bool {
	return piecesOn(f) && eitherSide(f, advancedPasserOf)
}

func pawnOnSeventh(f *features) bool {
	return f.pawns(chess.White)&seventhRanks[chess.White] != 0 || f.pawns(chess.Black)&seventhRanks[chess.Black] != 0
}

func pawnAttacks(c chess.Color, pawns chess.Bitboard) chess.Bitboard {
	step := pawns.Shift(forwardSteps[c])
	return step.Shift(chess.East) | step.Shift(chess.West)
}
