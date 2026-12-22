package search

import "github.com/SuzerainY/stone-chess-go/internal/board"

const (
	fiftyMoveWhole = 120
	FiftyMoveKnee  = 40
)

type fiftyMoveScales [board.FiftyMovePlies + 1]int32

var fiftyMoveScaling = newFiftyMoveScaling()

func newFiftyMoveScaling() fiftyMoveScales {
	var f fiftyMoveScales
	for clock := range f {
		f[clock] = int32(fiftyMoveWhole - max(0, clock-FiftyMoveKnee))
	}
	return f
}

func (f *fiftyMoveScales) scale(score, halfmove int) int {
	return score * int(f[min(uint(halfmove), board.FiftyMovePlies)]) / fiftyMoveWhole
}
