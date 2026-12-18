package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const rootCounted = 1

type walkedPV [MaxPly]chess.Move

type walkEnd uint8

const (
	endsOpen walkEnd = iota
	endsInCheckmate
	endsInStalemate
)

func (s *Searcher) shownLine(p *board.Position, line []chess.Move, depth, score int) []chess.Move {
	if distance := max(score, -score); distance >= MateBound {
		walked, end := s.walk(p, line, MaxPly)
		return keptWalk(walked, line, end == endsInCheckmate && len(walked) == Mate-distance)
	}
	walked, end := s.walk(p, line, min(max(depth, len(line)), MaxPly))
	return keptWalk(walked, line, end == endsOpen || end == endsInStalemate && score == Draw)
}

func keptWalk(walked, searched []chess.Move, consistent bool) []chess.Move {
	if consistent {
		return walked
	}
	return searched
}

func (s *Searcher) walk(p *board.Position, line []chess.Move, limit int) ([]chess.Move, walkEnd) {
	n := copy(s.walked[:], line)
	for i, m := range s.walked[:n] {
		s.undo[i] = p.Make(m)
	}
	for n < limit {
		m, ok := s.walkOn(p, n)
		if !ok {
			break
		}
		s.walked[n], s.undo[n] = m, p.Make(m)
		n++
	}
	end := s.ending(p)
	for i := n - 1; i >= 0; i-- {
		p.Unmake(s.walked[i], s.undo[i])
	}
	return s.walked[:n], end
}

func (s *Searcher) walkOn(p *board.Position, ply int) (chess.Move, bool) {
	m := s.tt.probe(p.Key()).move()
	return m, !p.IsDraw(ply+rootCounted) && p.IsLegal(m)
}

func (s *Searcher) ending(p *board.Position) walkEnd {
	p.GenerateLegal(&s.generated)
	if s.generated.Len() > 0 {
		return endsOpen
	}
	if p.InCheck() {
		return endsInCheckmate
	}
	return endsInStalemate
}
