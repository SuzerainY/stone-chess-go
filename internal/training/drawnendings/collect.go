package drawnendings

import (
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	CandidatesPerType = 240
	plySalt           = 0x64726177706c79
)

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
	reached := Reached(&start, g.Moves, g.Number)
	for i := range reached {
		c.add(g.Number, &reached[i])
	}
}

func Reached(start *board.Position, moves []chess.Move, game uint64) []board.Position {
	return positionsAt(start, moves, chosenPlies(qualifyingPlies(start, moves), game))
}

type typePlies struct {
	signature Signature
	plies     []int
}

func qualifyingPlies(start *board.Position, moves []chess.Move) []typePlies {
	var types []typePlies
	index := map[Signature]int{}
	p := *start
	held, last := 0, Signature{}
	for ply, m := range moves {
		s := SignatureOf(&p)
		held = (held + 1) * indicator(s == last)
		last = s
		if ply >= netdata.OpeningPlies && held >= netdata.ImbalancePlies && candidate(&p, m) {
			i, seen := index[s]
			if !seen {
				i = len(types)
				index[s] = i
				types = append(types, typePlies{signature: s})
			}
			types[i].plies = append(types[i].plies, ply)
		}
		p.Make(m)
	}
	return types
}

func chosenPlies(types []typePlies, game uint64) []int {
	source := chess.NumberedSplitMix(plySalt, game)
	chosen := make([]int, len(types))
	for i := range types {
		chosen[i] = types[i].plies[source.Below(len(types[i].plies))]
	}
	slices.Sort(chosen)
	return chosen
}

func positionsAt(start *board.Position, moves []chess.Move, plies []int) []board.Position {
	positions := make([]board.Position, 0, len(plies))
	p := *start
	for ply, m := range moves {
		if len(positions) < len(plies) && plies[len(positions)] == ply {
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
