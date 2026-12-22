package search

import "github.com/SuzerainY/stone-chess-go/internal/board"

const fiftyMoveWhole = 120

type fiftyMoveScales [board.FiftyMovePlies + 1]int32

var fiftyMoveScaling = unscaledFiftyMove()

func unscaledFiftyMove() fiftyMoveScales {
	var f fiftyMoveScales
	for clock := range f {
		f[clock] = fiftyMoveWhole
	}
	return f
}

func (f *fiftyMoveScales) scale(score, halfmove int) int {
	return score * int(f[min(uint(halfmove), board.FiftyMovePlies)]) / fiftyMoveWhole
}
