package eval

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	centreLow     = 3
	centreHigh    = 4
	firstPawnRank = 1
)

func fileRank(sq chess.Square) (int, int) {
	return int(sq.File()), int(sq.Rank())
}

func centreDistance(x int) int {
	return max(centreLow-x, x-centreHigh)
}

func squareCentreDistance(sq chess.Square) int {
	f, r := fileRank(sq)
	return centreDistance(f) + centreDistance(r)
}
