package search

import "github.com/SuzerainY/stone-chess-go/v2/internal/board"

type CutoffKind uint8

const (
	HashMoveCutoff CutoffKind = iota
	NoisyCutoff
	QuietCutoff
	NumCutoffKinds
)

const CutoffSlots = 16

type Cutoffs [NumCutoffKinds][CutoffSlots]uint64

func (c *Cutoffs) count(p *board.Position, order *moveOrder, cut int) {
	c[cutoffKind(p, order, cut)][min(cut, CutoffSlots-1)]++
}

func cutoffKind(p *board.Position, order *moveOrder, cut int) CutoffKind {
	if order.key(cut) >= pvKey {
		return HashMoveCutoff
	}
	if isQuiet(p, order.searched(cut)) {
		return QuietCutoff
	}
	return NoisyCutoff
}

func (c *Cutoffs) Add(other *Cutoffs) {
	for kind := range c {
		for slot := range c[kind] {
			c[kind][slot] += other[kind][slot]
		}
	}
}

func (s *Searcher) Cutoffs() Cutoffs {
	return s.cutoffs
}
