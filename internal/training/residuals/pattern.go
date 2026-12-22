package residuals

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
	RookOpen
	RookHalfOpen
	NumPatterns
)

type sideCounts struct {
	defects eval.PawnDefects
	rooks   eval.RookFiles
}

var (
	sideWithMore = map[bool]chess.Color{false: chess.Black, true: chess.White}
	patternNames = [NumPatterns]string{
		Isolated: "isolated", Backward: "backward", Doubled: "doubled",
		RookOpen: "rook-open", RookHalfOpen: "rook-half-open",
	}
	patternCounts = [NumPatterns]func(*sideCounts) int{
		Isolated: func(s *sideCounts) int {
			return s.defects[eval.IsolatedOpposed] + s.defects[eval.IsolatedUnopposed]
		},
		Backward: func(s *sideCounts) int {
			return s.defects[eval.BackwardOpposed] + s.defects[eval.BackwardUnopposed]
		},
		Doubled:      func(s *sideCounts) int { return s.defects[eval.Doubled] },
		RookOpen:     func(s *sideCounts) int { return s.rooks[eval.OpenFile] },
		RookHalfOpen: func(s *sideCounts) int { return s.rooks[eval.HalfOpenFile] },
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
	Side    chess.Color
	Shown   bool
	Counted bool
}

func countsOf(pos *board.Position, c chess.Color) sideCounts {
	return sideCounts{defects: eval.CountPawnDefects(pos, c), rooks: eval.CountRookFiles(pos, c)}
}

func Judge(pos *board.Position) [NumPatterns]Showing {
	sides := [chess.NumColors]sideCounts{countsOf(pos, chess.White), countsOf(pos, chess.Black)}
	within := populationsHolding(pos)
	var shows [NumPatterns]Showing
	for p := range NumPatterns {
		w, b := patternCounts[p](&sides[chess.White]), patternCounts[p](&sides[chess.Black])
		counted := within[populationOf[p]]
		shows[p] = Showing{Side: sideWithMore[w > b], Shown: counted && w != b, Counted: counted}
	}
	return shows
}
