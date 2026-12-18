package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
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
	return s.quiesceMoves(p, ply, alpha, beta, -Infinity, s.generated.Moves())
}

func (s *Searcher) captures(p *board.Position, ply, alpha, beta int) int {
	standPat := eval.Evaluate(p)
	if standPat >= beta {
		return standPat
	}
	p.GenerateNoisy(&s.generated)
	return s.quiesceMoves(p, ply, max(alpha, standPat), beta, standPat, withoutLosingCaptures(p, s.generated.Moves()))
}

func withoutLosingCaptures(p *board.Position, moves []chess.Move) []chess.Move {
	kept := moves[:0]
	for _, m := range moves {
		if m.Kind() == chess.Promotion || see(p, m, 0) {
			kept = append(kept, m)
		}
	}
	return kept
}

func (s *Searcher) quiesceMoves(p *board.Position, ply, alpha, beta, best int, moves []chess.Move) int {
	order := &s.frames[ply].order
	quiet := s.quietScorerAt(p, ply)
	order.fill(p, moves, noMove, noMove, &quiet)
	for i := range order.count {
		m := order.next(i)
		u := s.play(p, m, ply)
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
