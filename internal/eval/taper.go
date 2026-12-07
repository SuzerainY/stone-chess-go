package eval

import "github.com/SuzerainY/stone-chess-go/internal/chess"

const maxPhase = 24

var phaseWeights = [chess.NumPieceTypes]int{chess.Knight: 1, chess.Bishop: 1, chess.Rook: 2, chess.Queen: 4}

func gamePhase(s sums) int {
	return min(s.phase, maxPhase)
}

func taper(mg, eg, phase int) int {
	return (mg*phase + eg*(maxPhase-phase)) / maxPhase
}
