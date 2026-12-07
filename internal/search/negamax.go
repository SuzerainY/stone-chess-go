package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

func (s *Searcher) negamax(p *board.Position, depth, ply, alpha, beta int, onPV bool) int {
	s.nodes++
	s.pv.clear(ply)
	if s.aborting() {
		return Draw
	}
	if score, ok := leaf(p, depth, ply); ok {
		return score
	}
	return s.moves(p, depth, ply, alpha, beta, onPV)
}

func leaf(p *board.Position, depth, ply int) (int, bool) {
	if ply == MaxPly {
		return eval.Evaluate(p), true
	}
	if p.IsDraw(ply) {
		return Draw, true
	}
	if depth == 0 {
		return eval.Evaluate(p), true
	}
	return 0, false
}

func (s *Searcher) moves(p *board.Position, depth, ply, alpha, beta int, onPV bool) int {
	list := &s.lists[ply]
	p.GenerateLegal(list)
	moves := list.Moves()
	if len(moves) == 0 {
		return noMoveScore(p, ply)
	}
	followsPV := onPV && s.previous.putFirst(moves, ply)
	best := -Infinity
	for i, m := range moves {
		u := p.Make(m)
		score := -s.negamax(p, depth-1, ply+1, -beta, -alpha, followsPV && i == 0)
		p.Unmake(m, u)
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
		alpha = score
		s.pv.update(ply, m)
		if alpha >= beta {
			break
		}
	}
	return best
}

func noMoveScore(p *board.Position, ply int) int {
	if p.InCheck() {
		return -Mate + ply
	}
	return Draw
}
