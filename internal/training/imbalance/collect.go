package imbalance

import (
	"fmt"
	"math"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/notation"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

const (
	MaxPerClass        = 500
	CandidatesPerClass = 1200
	SelfPlaySource     = "self-play"
	noLimit            = math.MaxInt
)

var (
	Minimums = [netdata.NumImbalances]int{
		netdata.QueenVsTwoRooks:       200,
		netdata.RookVsBishopAndKnight: 200,
		netdata.ExchangeForAPawn:      200,
		netdata.QueenVsThreeMinors:    100,
	}
	selfPlayLimits = [netdata.NumImbalances]int{
		CandidatesPerClass, CandidatesPerClass, CandidatesPerClass, CandidatesPerClass,
	}
	limitsWhenShort = [2]int{0, noLimit}
)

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
		c.addReached(SelfPlaySource, &start, g.Moves, s.Imbalances(g), &selfPlayLimits)
	}
}

func (c *Collector) PGNLimits() [netdata.NumImbalances]int {
	var limits [netdata.NumImbalances]int
	for i := range c.classes {
		limits[i] = limitsWhenShort[indicator(len(c.classes[i]) < Minimums[i])]
	}
	return limits
}

func (c *Collector) AddPGN(source, text string, limits *[netdata.NumImbalances]int) error {
	if err := checkSource(source); err != nil {
		return err
	}
	games, err := notation.ParseGames(text)
	if err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}
	for i := range games {
		start, err := board.ParseFEN(games[i].StartFEN)
		if err != nil {
			return fmt.Errorf("%s: game %d: %w", source, i+1, err)
		}
		moves := movesOf(&games[i])
		c.addReached(source, &start, moves, netdata.ReachedImbalances(&start, moves), limits)
	}
	return nil
}

func movesOf(g *notation.Game) []chess.Move {
	moves := make([]chess.Move, len(g.Plies))
	for i := range g.Plies {
		moves[i] = g.Plies[i].Move
	}
	return moves
}

func (c *Collector) addReached(source string, start *board.Position, moves []chess.Move,
	reached [netdata.NumImbalances]int, limits *[netdata.NumImbalances]int,
) {
	p := *start
	for ply, m := range moves {
		for i, at := range reached {
			if at == ply {
				c.add(netdata.Imbalance(i), source, &p, limits[i])
			}
		}
		p.Make(m)
	}
}

func (c *Collector) add(i netdata.Imbalance, source string, p *board.Position, limit int) {
	if len(c.classes[i]) >= limit || c.keys[p.Key()] {
		return
	}
	c.keys[p.Key()] = true
	c.classes[i] = append(c.classes[i], Position{Class: i, Source: source, FEN: p.FEN()})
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
