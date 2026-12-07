package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const maxPhase = 24

var phaseWeights = [chess.NumPieceTypes]int{chess.Knight: 1, chess.Bishop: 1, chess.Rook: 2, chess.Queen: 4}

func phase(p *board.Position) int {
	sum := 0
	for pc := range chess.NoPiece {
		sum += phaseWeights[pc.Type()] * p.Pieces(pc).Count()
	}
	return min(sum, maxPhase)
}

func taper(mg, eg, phase int) int {
	return (mg*phase + eg*(maxPhase-phase)) / maxPhase
}
