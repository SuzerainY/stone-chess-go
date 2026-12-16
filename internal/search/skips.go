package search

import "github.com/SuzerainY/stone-chess-go/internal/board"

type skipRules struct {
	quietsLeft    int
	exchangeFloor int
}

var skipNothing = skipRules{quietsLeft: neverLate, exchangeFloor: anyExchange}

func (s *Searcher) skipRulesAt(depth, ply, alpha, beta int) skipRules {
	if !zeroWindow(alpha, beta) || s.frames[ply].inCheck {
		return skipNothing
	}
	return skipRules{quietsLeft: s.lateMoves[depth], exchangeFloor: s.losingCaptures[depth]}
}

func (s *Searcher) skipMoves(p *board.Position, order *moveOrder, from, depth int, rules *skipRules) {
	if rules.exchangeFloor != anyExchange {
		s.skipLosingCaptures(p, order, from, depth, rules.exchangeFloor)
		rules.exchangeFloor = anyExchange
	}
	if rules.quietsLeft <= 0 {
		s.skipLateQuiets(p, order, from, depth)
		rules.quietsLeft = neverLate
	}
}
