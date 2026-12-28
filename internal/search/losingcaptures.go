package search

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	losingCaptureMaxDepth   = 4
	losingCaptureLossPerPly = 100
	anyExchange             = -Infinity
)

type exchangeFloors [MaxPly + 1]int

var losingCaptureFloors = newLosingCaptureFloors()

func newLosingCaptureFloors() exchangeFloors {
	f := anyExchangeFloors()
	for depth := 1; depth <= losingCaptureMaxDepth; depth++ {
		f[depth] = -losingCaptureLossPerPly * depth
	}
	return f
}

func anyExchangeFloors() exchangeFloors {
	var f exchangeFloors
	for depth := range f {
		f[depth] = anyExchange
	}
	return f
}

func (s *Searcher) skipLosingCaptures(p *board.Position, order *moveOrder, from, depth, floor int) {
	s.prunings.LosingCaptures[depth] += order.drop(from, func(i int) bool {
		m := order.searched(i)
		return p.IsCapture(m) && !see(p, m, floor) && !givesCheck(p, m)
	})
}

func givesCheck(p *board.Position, m chess.Move) bool {
	checks := p.Checks()
	return p.GivesCheck(m, &checks)
}
