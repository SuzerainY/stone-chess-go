package search

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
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

type captureBand struct {
	low  int
	span uint
}

var plainCaptures = newPlainCaptures()

func newPlainCaptures() captureBand {
	low := mvvLva(chess.Pawn, chess.King)
	return captureBand{low: low, span: uint(mvvLva(chess.Queen, chess.Pawn) - low + 1)}
}

func (b captureBand) holds(key int) bool {
	return uint(key-b.low) < b.span
}

func capturesToDefer(inCheck bool) captureBand {
	if inCheck {
		return captureBand{}
	}
	return plainCaptures
}

func (o *moveOrder) begin(tableMove, pv chess.Move, inCheck bool) {
	o.count, o.stage, o.hints = 0, hintedStage, hints{table: tableMove, pv: pv}
	o.aside, o.deferred = board.MaxMoves, capturesToDefer(inCheck)
}

func (o *moveOrder) push(m chess.Move, key int) {
	o.entries[o.count] = uint64(key+keyBias)<<keyShift | uint64(board.MaxMoves-1-o.count)<<indexShift | uint64(m)
	o.count++
}

func (s *Searcher) pick(p *board.Position, order *moveOrder, i, depth, ply int, rules *skipRules) bool {
	for order.has(i) || s.restock(p, order, depth, ply, rules) {
		order.next(i)
		if !order.loses(p, i) {
			return true
		}
		order.setAside(i)
	}
	return false
}

func (o *moveOrder) loses(p *board.Position, i int) bool {
	return o.deferred.holds(o.key(i)) && !see(p, o.searched(i), 0)
}

func (o *moveOrder) setAside(i int) {
	o.aside--
	o.entries[o.aside] = o.entries[i] - losingEntryDrop
	o.count--
	o.entries[i] = o.entries[o.count]
}

func (o *moveOrder) restoreLosing() {
	o.count += copy(o.entries[o.count:], o.entries[o.aside:])
	o.aside = board.MaxMoves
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
		order.restoreLosing()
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
