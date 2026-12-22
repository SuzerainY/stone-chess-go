package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

func (s *Searcher) negamax(p *board.Position, depth, ply, alpha, beta int, onPrevious bool) int {
	if depth == 0 {
		return s.quiesce(p, ply, alpha, beta)
	}
	if score, done := s.enter(p, ply); done {
		return score
	}
	hit := s.tt.probe(p.Key())
	if score, cut := tableCutoff(p, hit, depth, ply, alpha, beta); cut {
		return score
	}
	s.assess(p, ply)
	if s.reverseFutilityPrunes(p, depth, ply, alpha, beta) {
		s.prunings.ReverseFutility[depth]++
		return beta
	}
	if score, cut := s.nullMove(p, depth, ply, alpha, beta); cut {
		return score
	}
	return s.moves(p, depth, ply, alpha, beta, onPrevious, hit.move())
}

func (s *Searcher) enter(p *board.Position, ply int) (int, bool) {
	s.nodes++
	s.pv.clear(ply)
	if s.aborting() {
		return Draw, true
	}
	return terminal(s.fiftyMove, p, ply)
}

const noMoveSearched = -Infinity

func terminal(scales *fiftyMoveScales, p *board.Position, ply int) (int, bool) {
	if ply == MaxPly {
		return scales.scale(eval.Evaluate(p), p.Halfmove()), true
	}
	if p.IsDraw(ply) {
		return Draw, true
	}
	return 0, false
}

func (s *Searcher) moves(p *board.Position, depth, ply, alpha, beta int, onPrevious bool, tableMove chess.Move) int {
	order := &s.frameAt(ply).order
	pv := s.previous.moveAt(ply, onPrevious)
	order.begin(tableMove, pv, s.frameAt(ply).inCheck)
	best, bestMove := s.searchInOrder(p, order, pv, depth, ply, alpha, beta)
	if best == noMoveSearched {
		return noMoveScore(p, ply)
	}
	s.remember(p, bestMove, best, depth, ply, alpha, beta)
	return best
}

func (s *Searcher) orderMoves(
	p *board.Position, moves []chess.Move, ply int, onPrevious bool, tableMove chess.Move,
) (*moveOrder, chess.Move) {
	pv := s.previous.moveAt(ply, onPrevious)
	order := &s.frameAt(ply).order
	quiet := s.quietScorerAt(p, ply)
	order.fill(p, moves, pv, tableMove, &quiet)
	return order, pv
}

func (s *Searcher) remember(p *board.Position, m chess.Move, score, depth, ply, alpha, beta int) {
	if !s.aborted {
		s.tt.store(p.Key(), newRecord(m, toTable(score, ply), depth, boundOf(score, alpha, beta)))
	}
}

func (s *Searcher) searchInOrder(
	p *board.Position, order *moveOrder, pv chess.Move, depth, ply, alpha, beta int,
) (int, chess.Move) {
	best, bestMove := noMoveSearched, noMove
	rules := s.skipRulesAt(depth, ply, alpha, beta)
	for i := 0; s.pick(p, order, i, depth, ply, &rules); i++ {
		m := order.searched(i)
		u := p.Make(m)
		scout := scoutBeta(i, alpha, beta)
		reduced := s.childDepth(p, order, i, depth, ply, alpha, beta)
		score := -s.negamax(p, reduced, ply+1, -scout, -alpha, m == pv)
		if s.searchesAgain(score, scout, beta, reduced < depth-1) {
			score = s.searchAgain(p, depth, reduced, ply, alpha, beta, m == pv)
		}
		p.Unmake(m, u)
		if s.aborted {
			return Draw, noMove
		}
		best = max(best, score)
		if score > alpha {
			alpha, bestMove = score, m
			s.pv.update(ply, m)
		}
		if alpha >= beta {
			s.recordCutoff(p, order, i, depth, ply)
			break
		}
		rules.quietsLeft -= quietCount(p, m)
		if best > -MateBound {
			s.skipMoves(p, order, i+1, depth, &rules)
		}
	}
	return best, bestMove
}

func scoutBeta(i, alpha, beta int) int {
	if i == 0 {
		return beta
	}
	return alpha + 1
}

func (s *Searcher) searchesAgain(score, scout, beta int, reduced bool) bool {
	return score >= scout && (score < beta || reduced) && !s.aborted
}

func zeroWindow(alpha, beta int) bool {
	return beta-alpha == 1
}

func (s *Searcher) searchAgain(p *board.Position, depth, reduced, ply, alpha, beta int, onPrevious bool) int {
	if reduced < depth-1 {
		score := s.verifyReduction(p, depth, ply, alpha, onPrevious)
		if !s.searchesAgain(score, alpha+1, beta, false) {
			return score
		}
	}
	score := -s.negamax(p, depth-1, ply+1, -beta, -alpha, onPrevious)
	s.researches.record(score, alpha)
	return score
}

func (s *Searcher) verifyReduction(p *board.Position, depth, ply, alpha int, onPrevious bool) int {
	score := -s.negamax(p, depth-1, ply+1, -alpha-1, -alpha, onPrevious)
	s.reduced.record(score, alpha)
	return score
}

func (s *Searcher) recordCutoff(p *board.Position, order *moveOrder, cut, depth, ply int) {
	s.cutoffs.count(p, order, cut)
	m := order.searched(cut)
	if !isQuiet(p, m) {
		return
	}
	s.frameAt(ply).killers.add(m)
	delta := historyDelta(depth)
	s.history.reward(p.Side(), m, delta)
	for i := range cut {
		if tried := order.searched(i); isQuiet(p, tried) {
			s.history.reward(p.Side(), tried, -delta)
		}
	}
}

func noMoveScore(p *board.Position, ply int) int {
	if p.InCheck() {
		return mated(ply)
	}
	return Draw
}

func mated(ply int) int {
	return -Mate + ply
}
