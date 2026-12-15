package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const noEval = -Infinity

type frame struct {
	order     moveOrder
	killers   killerPair
	eval      int
	inCheck   bool
	afterNull bool
}

func (s *Searcher) assess(p *board.Position, ply int) {
	f := &s.frames[ply]
	f.inCheck = p.InCheck()
	f.eval = staticEval(p, f.inCheck)
}

func staticEval(p *board.Position, inCheck bool) int {
	if inCheck {
		return noEval
	}
	return eval.Evaluate(p)
}

func (s *Searcher) clearKillers() {
	for i := range s.frames {
		s.frames[i].killers = killerPair{}
	}
}
