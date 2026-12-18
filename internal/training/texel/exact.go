package texel

import (
	"io"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

var whiteSigns = [chess.NumColors]float64{chess.White: 1, chess.Black: -1}

func ExactLoss(r io.Reader, tr *eval.Tracer, w *eval.Weights, k float64) (float64, error) {
	total, n := 0.0, 0
	err := readLines(r, tr, func(t *eval.Trace, result float64) {
		miss := sigmoid(k, float64(t.Evaluate(w))*whiteSigns[t.Side]) - result
		total += miss * miss
		n++
	})
	if err != nil {
		return 0, err
	}
	return total / float64(n), nil
}
