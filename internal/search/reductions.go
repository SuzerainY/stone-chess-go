package search

import (
	"math"

	"github.com/SuzerainY/stone-chess-go/internal/board"
)

const (
	minReducedDepth  = 3
	minReducedMove   = 3
	reductionBias    = 0.5
	reductionDivisor = 2.5
	minChildDepth    = 1
	stalledReduction = 1
)

type reductionTable [improvements][MaxPly + 1][board.MaxMoves]uint8

var lateMoveReductions = newReductionTable()

func newReductionTable() reductionTable {
	var t reductionTable
	for depth := minReducedDepth; depth <= MaxPly; depth++ {
		for i := minReducedMove; i < board.MaxMoves; i++ {
			r := uint8(reductionBias + math.Log(float64(depth))*math.Log(float64(i+1))/reductionDivisor)
			t[improving][depth][i], t[notImproving][depth][i] = r, r+stalledReduction
		}
	}
	return t
}

func (s *Searcher) childDepth(child *board.Position, order *moveOrder, i, depth, ply, alpha, beta int) int {
	f := s.frameAt(ply)
	r := int(s.reductions[f.improvement][depth][i]) - pvNodeDiscount(alpha, beta)
	if r <= 0 || !orderedByHistory(order.key(i)) || f.inCheck || child.InCheck() {
		return depth - 1
	}
	s.reduced.Reduced++
	return max(depth-1-r, minChildDepth)
}

func pvNodeDiscount(alpha, beta int) int {
	return min(beta-alpha-1, 1)
}

func orderedByHistory(key int) bool {
	return uint(key+quietScoreLimit) <= 2*quietScoreLimit
}

type Reductions struct {
	Reduced    uint64
	Verified   uint64
	FailedHigh uint64
}

func (r *Reductions) record(score, alpha int) {
	r.Verified++
	if score > alpha {
		r.FailedHigh++
	}
}

func (r *Reductions) Add(other *Reductions) {
	r.Reduced += other.Reduced
	r.Verified += other.Verified
	r.FailedHigh += other.FailedHigh
}

func (s *Searcher) Reductions() Reductions {
	return s.reduced
}
