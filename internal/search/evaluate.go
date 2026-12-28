package search

import "github.com/SuzerainY/stone-chess-go/internal/board"

const netScoreLimit = 10000

func (s *Searcher) evaluate(p *board.Position) int {
	return clampNetScore(s.stack.Evaluate(p))
}

func clampNetScore(score int) int {
	return min(max(score, -netScoreLimit), netScoreLimit)
}
