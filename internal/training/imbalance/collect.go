package imbalance

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	MaxPerClass        = 500
	CandidatesPerClass = 1200
	SelfPlaySource     = "self-play"
)

var Minimums = [netdata.NumImbalances]int{
	netdata.QueenVsTwoRooks:       200,
	netdata.RookVsBishopAndKnight: 200,
	netdata.ExchangeForAPawn:      200,
	netdata.QueenVsThreeMinors:    100,
}

type Collector struct {
	classes [netdata.NumImbalances][]Position
	keys    map[uint64]bool
}

func NewCollector() *Collector {
	return &Collector{keys: map[uint64]bool{}}
}

func (c *Collector) AddSelfPlay(s *netdata.Selector, g *selfplay.Game) {
	if s.HeldOut(g) {
		start := board.StartPosition()
		c.addReached(&start, g.Moves, s.Imbalances(g))
	}
}

func (c *Collector) addReached(start *board.Position, moves []chess.Move, reached [netdata.NumImbalances]int) {
	eachReached(start, moves, reached, c.add)
}

func eachReached(start *board.Position, moves []chess.Move, reached [netdata.NumImbalances]int,
	add func(netdata.Imbalance, *board.Position),
) {
	p := *start
	for ply, m := range moves {
		for i, at := range reached {
			if at == ply {
				add(netdata.Imbalance(i), &p)
			}
		}
		p.Make(m)
	}
}

func (c *Collector) add(i netdata.Imbalance, p *board.Position) {
	if len(c.classes[i]) >= CandidatesPerClass || c.keys[p.Key()] {
		return
	}
	c.keys[p.Key()] = true
	c.classes[i] = append(c.classes[i], Position{Class: i, Source: SelfPlaySource, FEN: p.FEN()})
}

func (c *Collector) Counts() [netdata.NumImbalances]int {
	var counts [netdata.NumImbalances]int
	for i := range c.classes {
		counts[i] = len(c.classes[i])
	}
	return counts
}

func (c *Collector) File() File {
	return File{Positions: c.positions()}
}

func (c *Collector) positions() []Position {
	var positions []Position
	for i := range c.classes {
		positions = append(positions, c.classes[i]...)
	}
	return positions
}
