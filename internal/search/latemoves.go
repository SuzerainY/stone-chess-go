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

func (s *Searcher) quietsAllowed(depth, ply, alpha, beta int) int {
	if !zeroWindow(alpha, beta) || s.frames[ply].inCheck {
		return neverLate
	}
	return s.lateMoves[depth]
}

func quietCount(p *board.Position, m chess.Move) int {
	if isQuiet(p, m) {
		return 1
	}
	return 0
}

func (s *Searcher) skipLateQuiets(p *board.Position, order *moveOrder, from, depth int) int {
	checks := p.Checks()
	kept := from
	for i := from; i < order.count; i++ {
		if orderedByHistory(order.key(i)) && !p.QuietMoveChecks(order.searched(i), &checks) {
			continue
		}
		order.entries[kept] = order.entries[i]
		kept++
	}
	s.prunings.LateMoves[depth] += uint64(order.count - kept)
	order.count = kept
	return neverLate
}
