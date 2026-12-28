package residuals

import (
	"strconv"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

type population uint8

const (
	everyPosition population = iota
	rookedMiddlegames
	numPopulations
)

const rookedFromPhase = 6

var (
	populationOf = [NumPatterns]population{
		Isolated: everyPosition, Backward: everyPosition, Doubled: everyPosition,
		RookOpen: rookedMiddlegames, RookHalfOpen: rookedMiddlegames,
	}
	populationNames = [numPopulations]string{
		everyPosition: "every position",
		rookedMiddlegames: "positions where each side has a rook and the phase is at least " +
			strconv.Itoa(rookedFromPhase),
	}
	populationTests = [numPopulations]func(*board.Position) bool{
		everyPosition:     func(*board.Position) bool { return true },
		rookedMiddlegames: eachSideHasARookFromPhase,
	}
)

func (p population) String() string {
	return populationNames[p]
}

func eachSideHasARookFromPhase(pos *board.Position) bool {
	return pos.Pieces(chess.WhiteRook) != 0 && pos.Pieces(chess.BlackRook) != 0 && eval.Phase(pos) >= rookedFromPhase
}

func populationsHolding(pos *board.Position) [numPopulations]bool {
	var within [numPopulations]bool
	for i := range numPopulations {
		within[i] = populationTests[i](pos)
	}
	return within
}
