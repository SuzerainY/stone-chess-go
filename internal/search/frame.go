package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
)

type frame struct {
	order     moveOrder
	killers   killerPair
	inCheck   bool
	afterNull bool
}

func (s *Searcher) assess(p *board.Position, ply int) {
	s.frames[ply].inCheck = p.InCheck()
}

func (s *Searcher) clearKillers() {
	for i := range s.frames {
		s.frames[i].killers = killerPair{}
	}
}
