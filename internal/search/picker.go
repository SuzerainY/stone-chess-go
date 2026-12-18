package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

type stage uint8

const (
	hintedStage stage = iota
	noisyStage
	quietStage
	doneStage
)

type hints struct {
	table, pv chess.Move
}

func (h hints) has(m chess.Move) bool {
	return m == h.table || m == h.pv
}

func (o *moveOrder) begin(tableMove, pv chess.Move) {
	o.count, o.stage, o.hints = 0, hintedStage, hints{table: tableMove, pv: pv}
}

func (o *moveOrder) push(m chess.Move, key int) {
	o.entries[o.count] = uint64(key+keyBias)<<keyShift | uint64(board.MaxMoves-1-o.count)<<indexShift | uint64(m)
	o.count++
}

func (s *Searcher) pick(p *board.Position, order *moveOrder, i, depth, ply int, rules *skipRules) bool {
	if !order.has(i) && !s.restock(p, order, depth, ply, rules) {
		return false
	}
	order.next(i)
	return true
}

func (s *Searcher) restock(p *board.Position, order *moveOrder, depth, ply int, rules *skipRules) bool {
	from := order.count
	for !order.has(from) && order.stage < doneStage {
		s.stock(p, order, ply)
		order.stage++
		s.skipStocked(p, order, from, depth, rules)
	}
	return order.has(from)
}

func (s *Searcher) stock(p *board.Position, order *moveOrder, ply int) {
	switch order.stage {
	case hintedStage:
		order.pushHints(p)
	case noisyStage:
		p.GenerateNoisy(&s.generated)
		order.pushNoisy(p, s.generated.Moves())
	case quietStage:
		p.GenerateQuiet(&s.generated)
		quiet := s.quietScorerAt(p, ply)
		order.pushQuiet(p, s.generated.Moves(), &quiet)
	case doneStage:
	}
}

func (o *moveOrder) pushHints(p *board.Position) {
	if p.IsLegal(o.hints.table) {
		o.push(o.hints.table, tableKey)
	}
	if o.hints.pv != o.hints.table && p.IsLegal(o.hints.pv) {
		o.push(o.hints.pv, pvKey)
	}
}

func (o *moveOrder) pushNoisy(p *board.Position, moves []chess.Move) {
	for _, m := range moves {
		if !o.hints.has(m) {
			o.push(m, orderKey(p, m))
		}
	}
}

func (o *moveOrder) pushQuiet(p *board.Position, moves []chess.Move, quiet *quietScorer) {
	for _, m := range moves {
		if o.hints.has(m) {
			continue
		}
		key := orderKey(p, m)
		if key == quietKey {
			key = quiet.score(m)
		}
		o.push(m, key)
	}
}
