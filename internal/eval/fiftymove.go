package eval

import "github.com/SuzerainY/stone-chess-go/internal/board"

const fiftyMoveScale = 200

func scaleFiftyMove(score, halfmove int) int {
	return score * (fiftyMoveScale - min(halfmove, board.FiftyMovePlies)) / fiftyMoveScale
}
