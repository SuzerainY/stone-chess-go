package nnue

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type Accumulator [chess.NumColors][Hidden]int16

func (n *Net) Refresh(a *Accumulator, p *board.Position) {
	a[chess.White] = n.featureBias
	a[chess.Black] = n.featureBias
	for pc := range chess.Piece(chess.NumPieces) {
		for b := p.Pieces(pc); b != 0; {
			sq := b.PopLSB()
			n.add(&a[chess.White], features[chess.White][pc][sq])
			n.add(&a[chess.Black], features[chess.Black][pc][sq])
		}
	}
}

func (n *Net) add(h *[Hidden]int16, input uint16) {
	w := &n.featureWeights[input]
	for i := range h {
		h[i] += w[i]
	}
}
