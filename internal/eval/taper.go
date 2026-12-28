package eval

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const MaxPhase = 24

var phaseWeights = [chess.NumPieceTypes]int{chess.Knight: 1, chess.Bishop: 1, chess.Rook: 2, chess.Queen: 4}

func gamePhase(s sums) int {
	return min(s.phase, MaxPhase)
}

func taper(mg, eg, phase int) int {
	return (mg*phase + eg*(MaxPhase-phase)) / MaxPhase
}

func Phase(p *board.Position) int {
	return gamePhase(tables.sum(p, chess.WhitePawn, chess.NoPiece))
}
