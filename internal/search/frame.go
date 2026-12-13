package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

type frame struct {
	order     moveOrder
	killers   killerPair
	eval      int
	inCheck   bool
	afterNull bool
}

func (s *Searcher) assess(p *board.Position, ply int) *frame {
	f := &s.frames[ply]
	f.inCheck = p.InCheck()
	f.eval = eval.Evaluate(p)
	return f
}

func (s *Searcher) clearKillers() {
	for i := range s.frames {
		s.frames[i].killers = killerPair{}
	}
}
