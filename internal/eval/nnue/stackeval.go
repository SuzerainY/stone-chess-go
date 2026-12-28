//go:build !nnuerefresh

package nnue

import "github.com/SuzerainY/stone-chess-go/internal/board"

func (s *Stack) Evaluate(p *board.Position) int {
	return s.net.Evaluate(&s.rows[s.top], p.Side())
}
