package search

import "github.com/SuzerainY/stone-chess-go/v2/internal/board"

const (
	reverseFutilityMaxDepth     = 6
	reverseFutilityMarginPerPly = 100
	reverseFutilityFloorPlies   = 1
	neverPrunes                 = 2 * Infinity
)

type futilityMargins [improvements][MaxPly + 1]int

var reverseFutilityMargins = newReverseFutilityMargins()

func newReverseFutilityMargins() futilityMargins {
	m := neverPruningMargins()
	for depth := 1; depth <= reverseFutilityMaxDepth; depth++ {
		for trend := range improvements {
			m[trend][depth] = reverseFutilityMarginPerPly * max(depth-int(trend), reverseFutilityFloorPlies)
		}
	}
	return m
}

func neverPruningMargins() futilityMargins {
	var m futilityMargins
	for trend := range m {
		for depth := range m[trend] {
			m[trend][depth] = neverPrunes
		}
	}
	return m
}

func (s *Searcher) reverseFutilityPrunes(p *board.Position, depth, ply, alpha, beta int) bool {
	f := s.frameAt(ply)
	return zeroWindow(alpha, beta) && beta > -MateBound && p.Halfmove() < untrustedHalfmove &&
		f.eval-s.futility[f.improvement][depth] >= beta && hasPieces(p)
}

type Prunings struct {
	ReverseFutility [MaxPly + 1]uint64
	LateMoves       [MaxPly + 1]uint64
	LosingCaptures  [MaxPly + 1]uint64
}

func (p *Prunings) Add(other *Prunings) {
	for depth := range p.ReverseFutility {
		p.ReverseFutility[depth] += other.ReverseFutility[depth]
		p.LateMoves[depth] += other.LateMoves[depth]
		p.LosingCaptures[depth] += other.LosingCaptures[depth]
	}
}

func (s *Searcher) Prunings() Prunings {
	return s.prunings
}
