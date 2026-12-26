package nnue

import "github.com/SuzerainY/stone-chess-go/internal/chess"

func (n *Net) Evaluate(a *Accumulator, side chess.Color) int {
	sum := activated(&a[side], &n.outputWeights[0]) + activated(&a[side.Other()], &n.outputWeights[1])
	return int((sum/QA + int32(n.outputBias)) * n.scale / (QA * QB))
}

func activated(h, w *[Hidden]int16) int32 {
	var sum int32
	for i := range h {
		x := min(max(int32(h[i]), 0), QA)
		sum += x * x * int32(w[i])
	}
	return sum
}
