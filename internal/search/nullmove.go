package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const (
	nullMinDepth      = 3
	nullBaseReduction = 3
	nullDepthDivisor  = 3
)

func (s *Searcher) nullMove(p *board.Position, depth, ply, alpha, beta int) (int, bool) {
	if !s.nullAllowed(p, depth, ply, alpha, beta) {
		return 0, false
	}
	u := p.MakeNull()
	child := &s.frames[ply+1]
	child.afterNull = true
	score := -s.negamax(p, nullDepth(depth), ply+1, -beta, 1-beta, false)
	child.afterNull = false
	p.UnmakeNull(u)
	if s.aborted {
		return Draw, true
	}
	return unprovenMate(score, beta), score >= beta
}

func (s *Searcher) nullAllowed(p *board.Position, depth, ply, alpha, beta int) bool {
	f := &s.frames[ply]
	return depth >= nullMinDepth && zeroWindow(alpha, beta) && !f.afterNull && p.Halfmove() < untrustedHalfmove &&
		!isMate(beta) && hasPieces(p) && !f.inCheck && eval.Evaluate(p) >= beta
}

func nullDepth(depth int) int {
	return max(depth-1-nullBaseReduction-depth/nullDepthDivisor, 0)
}

func isMate(score int) bool {
	return score >= MateBound || score <= -MateBound
}

func hasPieces(p *board.Position) bool {
	us := p.Side()
	kingAndPawns := p.Pieces(chess.NewPiece(us, chess.King)) | p.Pieces(chess.NewPiece(us, chess.Pawn))
	return p.Occupancy(us)&^kingAndPawns != 0
}

func unprovenMate(score, beta int) int {
	if score >= MateBound {
		return beta
	}
	return score
}
