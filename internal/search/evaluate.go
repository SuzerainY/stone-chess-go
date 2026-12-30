package search

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const netScoreLimit = 10000

func (s *Searcher) evaluate(p *board.Position, ply int) int {
	if eval.HasBareKing(p) {
		return s.bareKingScore(p, ply)
	}
	return clampNetScore(s.stack.Evaluate(p))
}

func (s *Searcher) bareKingScore(p *board.Position, ply int) int {
	score, ok := eval.KnownWin(p)
	if !ok {
		return clampNetScore(s.stack.Evaluate(p))
	}
	return knownWinScore(p, ply, score)
}

func knownWinScore(p *board.Position, ply, score int) int {
	var legal board.MoveList
	p.GenerateLegal(&legal)
	if legal.Len() == 0 {
		return noMoveScore(p, ply)
	}
	return clampNetScore(score)
}

func clampNetScore(score int) int {
	return min(max(score, -netScoreLimit), netScoreLimit)
}
