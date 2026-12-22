package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
)

const (
	noEval    = -Infinity
	ancestors = 2
)

type improvement uint8

const (
	notImproving improvement = iota
	improving
	improvements
)

type frame struct {
	order       moveOrder
	killers     killerPair
	eval        int
	unscaled    int
	reference   int
	inCheck     bool
	afterNull   bool
	improvement improvement
}

type frameStack [ancestors + MaxPly + 1]frame

func (s *Searcher) frameAt(ply int) *frame {
	return &s.frames[ply+ancestors]
}

func (s *Searcher) markAncestors() {
	for i := range ancestors {
		s.frames[i].eval, s.frames[i].unscaled, s.frames[i].reference = noEval, noEval, noEval
	}
}

func (s *Searcher) assess(p *board.Position, ply int) {
	f, grandparent := s.frameAt(ply), s.frameAt(ply-ancestors)
	f.inCheck = p.InCheck()
	f.eval, f.unscaled, f.reference, f.improvement = noEval, noEval, grandparent.unscaled, notImproving
	if !f.inCheck {
		f.unscaled = s.pawns.Evaluate(p)
		f.eval = s.fiftyMove.scale(f.unscaled, p.Halfmove())
		f.reference = f.unscaled
		f.improvement = improvementOver(f.unscaled, grandparent.reference)
	}
}

func improvementOver(eval, reference int) improvement {
	if eval > reference {
		return improving
	}
	return notImproving
}

func (s *Searcher) clearKillers() {
	for i := range s.frames {
		s.frames[i].killers = killerPair{}
	}
}
