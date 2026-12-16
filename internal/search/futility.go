package search

import "github.com/SuzerainY/stone-chess-go/internal/board"

const (
	futilityMaxDepth     = 4
	futilityBaseMargin   = 100
	futilityMarginPerPly = 100
	notFutile            = -Infinity
)

var futilityMarginsByDepth = newFutilityMargins()

func newFutilityMargins() futilityMargins {
	m := neverPruningMargins()
	for depth := 1; depth <= futilityMaxDepth; depth++ {
		m[depth] = futilityBaseMargin + futilityMarginPerPly*depth
	}
	return m
}

func (s *Searcher) futileScore(p *board.Position, depth, ply, alpha int) int {
	score := s.frames[ply].eval + s.futility[depth]
	if score > alpha || alpha >= MateBound || p.Halfmove() >= untrustedHalfmove {
		return notFutile
	}
	return score
}

func (s *Searcher) skipFutileQuiets(p *board.Position, order *moveOrder, from, depth, score int) int {
	checks := p.Checks()
	skipped := order.drop(from, func(i int) bool {
		m := order.searched(i)
		return isQuiet(p, m) && !p.GivesCheck(m, &checks)
	})
	if skipped == 0 {
		return notFutile
	}
	s.prunings.Futility[depth] += skipped
	return score
}
