package texel

import (
	"io"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

var whiteSigns = [chess.NumColors]float64{chess.White: 1, chess.Black: -1}

func ExactLoss(r io.Reader, w *eval.Weights, k float64) (float64, error) {
	total, n := 0.0, 0
	err := readLines(r, func(l *labelled) {
		miss := sigmoid(k, float64(l.trace.Evaluate(w))*whiteSigns[l.trace.Side]) - l.result
		total += float64(miss * miss)
		n++
	})
	if err != nil {
		return 0, err
	}
	return total / float64(n), nil
}
