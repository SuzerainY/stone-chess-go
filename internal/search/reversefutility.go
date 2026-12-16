package search

import "github.com/SuzerainY/stone-chess-go/internal/board"

const (
	reverseFutilityMaxDepth     = 6
	reverseFutilityMarginPerPly = 100
	neverPrunes                 = 2 * Infinity
)

type futilityMargins [MaxPly + 1]int

var reverseFutilityMargins = newReverseFutilityMargins()

func newReverseFutilityMargins() futilityMargins {
	m := neverPruningMargins()
	for depth := 1; depth <= reverseFutilityMaxDepth; depth++ {
		m[depth] = reverseFutilityMarginPerPly * depth
	}
	return m
}

func neverPruningMargins() futilityMargins {
	var m futilityMargins
	for depth := range m {
		m[depth] = neverPrunes
	}
	return m
}

func (s *Searcher) reverseFutilityPrunes(p *board.Position, depth, ply, alpha, beta int) bool {
	return zeroWindow(alpha, beta) && beta > -MateBound && p.Halfmove() < untrustedHalfmove &&
		s.frames[ply].eval-s.reverseFutility[depth] >= beta && hasPieces(p)
}

type Prunings struct {
	ReverseFutility [MaxPly + 1]uint64
	LateMoves       [MaxPly + 1]uint64
	LosingCaptures  [MaxPly + 1]uint64
	Futility        [MaxPly + 1]uint64
}

func (p *Prunings) Add(other *Prunings) {
	for depth := range p.ReverseFutility {
		p.ReverseFutility[depth] += other.ReverseFutility[depth]
		p.LateMoves[depth] += other.LateMoves[depth]
		p.LosingCaptures[depth] += other.LosingCaptures[depth]
		p.Futility[depth] += other.Futility[depth]
	}
}

func (s *Searcher) Prunings() Prunings {
	return s.prunings
}
