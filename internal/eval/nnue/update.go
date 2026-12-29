package nnue

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type inputs struct {
	added, removed [2]uint16
}

type shape func(n *Net, dst, src *[Hidden]int16, in inputs)

var (
	present = newPresent()
	shapes  = [...]shape{(*Net).moveOne, (*Net).capture, (*Net).castle}
)

func newPresent() [chess.NoPiece + 1]int {
	var p [chess.NoPiece + 1]int
	for pc := range chess.NoPiece {
		p[pc] = 1
	}
	return p
}

func (n *Net) update(dst, src *Accumulator, c *board.Changes) {
	apply := shapes[present[c.Removed[1].Piece]+present[c.Added[1].Piece]]
	for perspective := range chess.Color(chess.NumColors) {
		in := inputsOf(perspective, c)
		apply(n, &dst[perspective], &src[perspective], in)
	}
}

func inputsOf(perspective chess.Color, c *board.Changes) inputs {
	f := &features[perspective]
	return inputs{
		added:   [2]uint16{f[c.Added[0].Piece][c.Added[0].Square], f[c.Added[1].Piece][c.Added[1].Square]},
		removed: [2]uint16{f[c.Removed[0].Piece][c.Removed[0].Square], f[c.Removed[1].Piece][c.Removed[1].Square]},
	}
}

func (n *Net) moveOne(dst, src *[Hidden]int16, in inputs) {
	addSub(dst, src, &n.featureWeights[in.added[0]], &n.featureWeights[in.removed[0]])
}

func (n *Net) capture(dst, src *[Hidden]int16, in inputs) {
	w := &n.featureWeights
	addSubSub(dst, src, &w[in.added[0]], &w[in.removed[0]], &w[in.removed[1]])
}

func (n *Net) castle(dst, src *[Hidden]int16, in inputs) {
	w := &n.featureWeights
	addAddSubSub(dst, src, &w[in.added[0]], &w[in.added[1]], &w[in.removed[0]], &w[in.removed[1]])
}
