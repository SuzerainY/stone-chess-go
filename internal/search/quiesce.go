package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

func (s *Searcher) quiesce(p *board.Position, ply, alpha, beta int) int {
	if score, done := s.enter(p, ply); done {
		return score
	}
	if p.InCheck() {
		return s.evasions(p, ply, alpha, beta)
	}
	return s.captures(p, ply, alpha, beta)
}

func (s *Searcher) evasions(p *board.Position, ply, alpha, beta int) int {
	p.GenerateLegal(&s.generated)
	if s.generated.Len() == 0 {
		return mated(ply)
	}
	return s.quiesceMoves(p, ply, alpha, beta, -Infinity)
}

func (s *Searcher) captures(p *board.Position, ply, alpha, beta int) int {
	standPat := eval.Evaluate(p)
	if standPat >= beta {
		return standPat
	}
	p.GenerateNoisy(&s.generated)
	return s.quiesceMoves(p, ply, max(alpha, standPat), beta, standPat)
}

func (s *Searcher) quiesceMoves(p *board.Position, ply, alpha, beta, best int) int {
	order := &s.frames[ply].order
	quiet := s.quietOrderAt(p, ply)
	order.fill(p, s.generated.Moves(), noMove, noMove, &quiet)
	for i := range order.count {
		m := order.next(i)
		u := p.Make(m)
		score := -s.quiesce(p, ply+1, -beta, -alpha)
		p.Unmake(m, u)
		if s.aborted {
			return Draw
		}
		best = max(best, score)
		alpha = max(alpha, score)
		if alpha >= beta {
			break
		}
	}
	return best
}
