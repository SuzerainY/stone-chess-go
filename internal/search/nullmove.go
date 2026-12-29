package search

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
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
	u := s.stack.MakeNull(p)
	child := s.frameAt(ply + 1)
	child.afterNull = true
	score := -s.negamax(p, nullDepth(depth), ply+1, -beta, 1-beta, false)
	child.afterNull = false
	s.stack.UnmakeNull(p, u)
	if s.aborted {
		return Draw, true
	}
	return unprovenMate(score, beta), score >= beta
}

func (s *Searcher) nullAllowed(p *board.Position, depth, ply, alpha, beta int) bool {
	f := s.frameAt(ply)
	return depth >= nullMinDepth && zeroWindow(alpha, beta) && !f.afterNull && p.Halfmove() < untrustedHalfmove &&
		!isMate(beta) && hasPieces(p) && f.eval >= beta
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
