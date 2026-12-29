package nnue

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

func (n *Net) Evaluate(a *Accumulator, side chess.Color) int {
	sum := int(activated(&a[side], &n.outputWeights[0])) + int(activated(&a[side.Other()], &n.outputWeights[1]))
	return (sum/QA + int(n.outputBias)) * int(n.scale) / (QA * QB)
}
