package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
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
	f.eval = s.staticEval(p, f.inCheck)
}

func (s *Searcher) staticEval(p *board.Position, inCheck bool) int {
	if inCheck {
		return noEval
	}
	return s.pawns.Evaluate(p)
}

func (s *Searcher) clearKillers() {
	for i := range s.frames {
		s.frames[i].killers = killerPair{}
	}
}
