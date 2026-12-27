package drawnendings

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

const CandidatesPerType = 240

type Collector struct {
	positions []Position
	perType   map[Signature]int
	keys      map[uint64]bool
}

func NewCollector() *Collector {
	return &Collector{perType: map[Signature]int{}, keys: map[uint64]bool{}}
}

func (c *Collector) AddSelfPlay(s *netdata.Selector, g *selfplay.Game) {
	if !s.HeldOut(g) {
		return
	}
	start := board.StartPosition()
	reached := Reached(&start, g.Moves)
	for i := range reached {
		c.add(g.Number, &reached[i])
	}
}

func Reached(start *board.Position, moves []chess.Move) []board.Position {
	var positions []board.Position
	reached := map[Signature]bool{}
	p := *start
	held, last := 0, Signature{}
	for ply, m := range moves {
		s := SignatureOf(&p)
		held = (held + 1) * indicator(s == last)
		last = s
		if ply >= netdata.OpeningPlies && held >= netdata.ImbalancePlies && !reached[s] && candidate(&p, m) {
			reached[s] = true
			positions = append(positions, p)
		}
		p.Make(m)
	}
	return positions
}

func candidate(p *board.Position, m chess.Move) bool {
	return Ending(p) && netdata.PositionVerdict(p, m) == netdata.Passed
}

func (c *Collector) add(game uint64, p *board.Position) {
	s := SignatureOf(p)
	if c.perType[s] >= CandidatesPerType || c.keys[p.Key()] {
		return
	}
	c.perType[s]++
	c.keys[p.Key()], c.keys[p.FlippedKey()] = true, true
	c.positions = append(c.positions, Position{Signature: s, Game: game, FEN: p.FEN()})
}

func (c *Collector) File() File {
	return File{Positions: c.positions}
}
