package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const rootCounted = 1

type walkedPV [MaxPly]chess.Move

func (s *Searcher) shownLine(p *board.Position, line []chess.Move, score int) []chess.Move {
	walked := s.walk(p, line)
	if distance := max(score, -score); distance >= MateBound && !s.matesAt(p, walked, Mate-distance) {
		return line
	}
	return walked
}

func (s *Searcher) walk(p *board.Position, line []chess.Move) []chess.Move {
	n := copy(s.walked[:], line)
	for i, m := range s.walked[:n] {
		s.undo[i] = p.Make(m)
	}
	for n < MaxPly {
		m, ok := s.walkOn(p, n)
		if !ok {
			break
		}
		s.walked[n], s.undo[n] = m, p.Make(m)
		n++
	}
	for i := n - 1; i >= 0; i-- {
		p.Unmake(s.walked[i], s.undo[i])
	}
	return s.walked[:n]
}

func (s *Searcher) walkOn(p *board.Position, ply int) (chess.Move, bool) {
	m := s.tt.probe(p.Key()).move()
	return m, !p.IsDraw(ply+rootCounted) && p.IsLegal(m)
}

func (s *Searcher) matesAt(p *board.Position, line []chess.Move, plies int) bool {
	return len(line) == plies && s.endsInMate(p, line)
}
