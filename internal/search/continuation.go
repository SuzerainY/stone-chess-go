package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const contPlies = 2

type (
	contRow   [chess.NumPieces][chess.NumSquares]int16
	contTable [chess.NumPieces][chess.NumSquares]contRow
)

type rowLink struct {
	read, write *contRow
}

type continuation struct {
	table    contTable
	nullRows [chess.NumColors]contRow
	zero     contRow
	sink     contRow
}

func (c *continuation) forget() {
	c.table = contTable{}
	c.nullRows = [chess.NumColors]contRow{}
}

func (c *continuation) unplayed() rowLink {
	return rowLink{read: &c.zero, write: &c.sink}
}

func linkTo(row *contRow) rowLink {
	return rowLink{read: row, write: row}
}

func (s *Searcher) play(p *board.Position, m chess.Move, ply int) board.Undo {
	s.played[ply+contPlies] = linkTo(&s.cont.table[p.PieceOn(m.From())][m.To()])
	return p.Make(m)
}

func (s *Searcher) pass(p *board.Position, ply int) board.Undo {
	s.played[ply+contPlies] = linkTo(&s.cont.nullRows[p.Side()])
	return p.MakeNull()
}

func (s *Searcher) rowsBefore(ply int) [contPlies]*contRow {
	return [contPlies]*contRow{s.played[ply+1].read, s.played[ply].read}
}

func (r *contRow) reward(piece chess.Piece, to chess.Square, delta int) {
	entry := &r[piece][to]
	*entry = int16(gravity(int(*entry), delta))
}

func (s *Searcher) rewardQuiet(p *board.Position, m chess.Move, ply, delta int) {
	s.history.reward(p.Side(), m, delta)
	piece, to := p.PieceOn(m.From()), m.To()
	for _, link := range s.played[ply : ply+contPlies] {
		link.write.reward(piece, to, delta)
	}
}
