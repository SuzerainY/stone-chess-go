package search

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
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
		s.frames[i].eval, s.frames[i].reference = noEval, noEval
	}
}

func (s *Searcher) assess(p *board.Position, ply int) {
	f, grandparent := s.frameAt(ply), s.frameAt(ply-ancestors)
	f.inCheck = p.InCheck()
	f.eval, f.reference, f.improvement = noEval, grandparent.eval, notImproving
	if !f.inCheck {
		f.eval = s.pawns.Evaluate(p)
		f.reference = f.eval
		f.improvement = improvementOver(f.eval, grandparent.reference)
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
