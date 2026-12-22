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
	f.eval = noEval
	if !f.inCheck {
		f.eval = s.fiftyMove.scale(s.pawns.Evaluate(p), p.Halfmove())
	}
}

func (s *Searcher) clearKillers() {
	for i := range s.frames {
		s.frames[i].killers = killerPair{}
	}
}
