package pawnresiduals

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

type Pattern uint8

const (
	Isolated Pattern = iota
	Backward
	Doubled
	NumPatterns
)

var (
	sideWithMore   = map[bool]chess.Color{false: chess.Black, true: chess.White}
	patternNames   = [NumPatterns]string{Isolated: "isolated", Backward: "backward", Doubled: "doubled"}
	patternDefects = [NumPatterns][]eval.PawnDefect{
		Isolated: {eval.IsolatedOpposed, eval.IsolatedUnopposed},
		Backward: {eval.BackwardOpposed, eval.BackwardUnopposed},
		Doubled:  {eval.Doubled},
	}
)

func (p Pattern) String() string {
	return patternNames[p]
}

func ParsePattern(name string) (Pattern, bool) {
	for p := range NumPatterns {
		if patternNames[p] == name {
			return p, true
		}
	}
	return NumPatterns, false
}

type Showing struct {
	Side  chess.Color
	Shown bool
}

func count(d *eval.PawnDefects, p Pattern) int {
	n := 0
	for _, defect := range patternDefects[p] {
		n += d[defect]
	}
	return n
}

func Judge(pos *board.Position) [NumPatterns]Showing {
	white, black := eval.CountPawnDefects(pos, chess.White), eval.CountPawnDefects(pos, chess.Black)
	var shows [NumPatterns]Showing
	for p := range NumPatterns {
		w, b := count(&white, p), count(&black, p)
		shows[p] = Showing{Side: sideWithMore[w > b], Shown: w != b}
	}
	return shows
}
