package search

import "github.com/SuzerainY/stone-chess-go/v2/internal/board"

type skipRules struct {
	quietsLeft    int
	exchangeFloor int
	skipsLosing   bool
	skipsLate     bool
}

var skipNothing = skipRules{quietsLeft: neverLate, exchangeFloor: anyExchange}

func (s *Searcher) skipRulesAt(depth, ply, alpha, beta int) skipRules {
	f := s.frameAt(ply)
	if !zeroWindow(alpha, beta) || f.inCheck {
		return skipNothing
	}
	return skipRules{quietsLeft: s.lateMoves[f.improvement][depth], exchangeFloor: s.losingCaptures[depth]}
}

func (s *Searcher) skipMoves(p *board.Position, order *moveOrder, from, depth int, rules *skipRules) {
	if rules.exchangeFloor != anyExchange && !rules.skipsLosing {
		rules.skipsLosing = true
		s.skipLosingCaptures(p, order, from, depth, rules.exchangeFloor)
	}
	if rules.quietsLeft <= 0 && !rules.skipsLate {
		rules.skipsLate = true
		s.skipLateQuiets(p, order, from, depth)
	}
}

func (s *Searcher) skipStocked(p *board.Position, order *moveOrder, from, depth int, rules *skipRules) {
	if rules.skipsLosing {
		s.skipLosingCaptures(p, order, from, depth, rules.exchangeFloor)
	}
	if rules.skipsLate {
		s.skipLateQuiets(p, order, from, depth)
	}
}
