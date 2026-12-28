package nnue

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type Stack struct {
	net  *Net
	rows []Accumulator
	top  int
}

func NewStack(n *Net, plies int) *Stack {
	return &Stack{net: n, rows: make([]Accumulator, plies+1)}
}

func (s *Stack) Reset(p *board.Position) {
	s.top = 0
	s.net.Refresh(&s.rows[0], p)
}

func (s *Stack) Make(p *board.Position, m chess.Move) board.Undo {
	c := p.Changes(m)
	s.net.update(&s.rows[s.top+1], &s.rows[s.top], &c)
	s.top++
	return p.Make(m)
}

func (s *Stack) Unmake(p *board.Position, m chess.Move, u board.Undo) {
	p.Unmake(m, u)
	s.top--
}

func (s *Stack) MakeNull(p *board.Position) board.Undo {
	s.rows[s.top+1] = s.rows[s.top]
	s.top++
	return p.MakeNull()
}

func (s *Stack) UnmakeNull(p *board.Position, u board.Undo) {
	p.UnmakeNull(u)
	s.top--
}

func (s *Stack) Evaluate(side chess.Color) int {
	return s.net.Evaluate(&s.rows[s.top], side)
}
