package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

func (s *Searcher) negamax(p *board.Position, depth, ply, alpha, beta int, onPV bool) int {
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
	if score, cut := s.nullMove(p, depth, ply, beta); cut {
		return score
	}
	return s.moves(p, depth, ply, alpha, beta, onPV, hit.move())
}

func (s *Searcher) enter(p *board.Position, ply int) (int, bool) {
	s.nodes++
	s.pv.clear(ply)
	if s.aborting() {
		return Draw, true
	}
	return terminal(p, ply)
}

func terminal(p *board.Position, ply int) (int, bool) {
	if ply == MaxPly {
		return eval.Evaluate(p), true
	}
	if p.IsDraw(ply) {
		return Draw, true
	}
	return 0, false
}

func (s *Searcher) moves(p *board.Position, depth, ply, alpha, beta int, onPV bool, tableMove chess.Move) int {
	p.GenerateLegal(&s.generated)
	if s.generated.Len() == 0 {
		return noMoveScore(p, ply)
	}
	pv := s.previous.moveAt(ply, onPV)
	order := &s.frames[ply].order
	quiet := s.quietOrderAt(p, ply)
	order.fill(p, s.generated.Moves(), pv, tableMove, &quiet)
	best, bestMove, alphaIn := -Infinity, noMove, alpha
	for i := range order.count {
		m := order.next(i)
		score := s.searchChild(p, m, depth, ply, alpha, beta, m == pv)
		if s.aborted {
			return Draw
		}
		if score <= best {
			continue
		}
		best = score
		if score <= alpha {
			continue
		}
		alpha, bestMove = score, m
		s.pv.update(ply, m)
		if alpha >= beta {
			s.learnCutoff(p, order, i, depth, ply)
			break
		}
	}
	s.tt.store(p.Key(), newRecord(bestMove, toTable(best, ply), depth, boundOf(best, alphaIn, beta)))
	return best
}

func (s *Searcher) searchChild(p *board.Position, m chess.Move, depth, ply, alpha, beta int, onPV bool) int {
	u := p.Make(m)
	score := -s.negamax(p, depth-1, ply+1, -beta, -alpha, onPV)
	p.Unmake(m, u)
	return score
}

func (s *Searcher) learnCutoff(p *board.Position, order *moveOrder, cut, depth, ply int) {
	m := order.searched(cut)
	if !isQuiet(p, m) {
		return
	}
	s.frames[ply].killers.add(m)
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
