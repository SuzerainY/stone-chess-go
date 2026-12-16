package search

import "github.com/SuzerainY/stone-chess-go/internal/board"

type skipRules struct {
	quietsLeft    int
	exchangeFloor int
	futileScore   int
}

var skipNothing = skipRules{quietsLeft: neverLate, exchangeFloor: anyExchange, futileScore: notFutile}

func (s *Searcher) skipRulesAt(p *board.Position, depth, ply, alpha, beta int) skipRules {
	if !zeroWindow(alpha, beta) || s.frames[ply].inCheck {
		return skipNothing
	}
	return skipRules{
		quietsLeft:    s.lateMoves[depth],
		exchangeFloor: s.losingCaptures[depth],
		futileScore:   s.futileScore(p, depth, ply, alpha),
	}
}

func (s *Searcher) skipMoves(p *board.Position, order *moveOrder, from, depth int, rules *skipRules) int {
	if rules.exchangeFloor != anyExchange {
		s.skipLosingCaptures(p, order, from, depth, rules.exchangeFloor)
		rules.exchangeFloor = anyExchange
	}
	if rules.futileScore != notFutile {
		skippedScore := s.skipFutileQuiets(p, order, from, depth, rules.futileScore)
		rules.futileScore, rules.quietsLeft = notFutile, neverLate
		return skippedScore
	}
	if rules.quietsLeft <= 0 {
		s.skipLateQuiets(p, order, from, depth)
		rules.quietsLeft = neverLate
	}
	return notFutile
}
