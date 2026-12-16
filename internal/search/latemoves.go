package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	lateMoveMaxDepth = 4
	lateMoveBase     = 3
	neverLate        = board.MaxMoves
)

type lateMoveCounts [MaxPly + 1]int

var lateMovesByDepth = newLateMoveCounts()

func newLateMoveCounts() lateMoveCounts {
	c := neverLateCounts()
	for depth := 1; depth <= lateMoveMaxDepth; depth++ {
		c[depth] = lateMoveBase + depth*depth
	}
	return c
}

func neverLateCounts() lateMoveCounts {
	var c lateMoveCounts
	for depth := range c {
		c[depth] = neverLate
	}
	return c
}

func quietCount(p *board.Position, m chess.Move) int {
	if isQuiet(p, m) {
		return 1
	}
	return 0
}

func (s *Searcher) skipLateQuiets(p *board.Position, order *moveOrder, from, depth int) {
	checks := p.Checks()
	s.prunings.LateMoves[depth] += order.drop(from, func(i int) bool {
		return orderedByHistory(order.key(i)) && !p.GivesCheck(order.searched(i), &checks)
	})
}
