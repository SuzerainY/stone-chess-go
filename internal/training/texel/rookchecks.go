package texel

import (
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

func rookFile(w *eval.Weights, h int, f eval.RookFile) int {
	mg, eg := eval.RookFileWeights(f)
	return w[[numHalves]int{mg, eg}[h]]
}

func ordersTheRookFiles(in *checkInput) (bool, error) {
	ok := true
	for h := range numHalves {
		open, halfOpen := rookFile(in.fitted, h, eval.OpenFile), rookFile(in.fitted, h, eval.HalfOpenFile)
		ok = ok && open >= halfOpen && halfOpen >= 0
	}
	return ok, nil
}

func DescribeRookFiles(seen *Occupancy) string {
	var b strings.Builder
	b.WriteString("sides with a rook on each kind of file")
	for f, n := range seen.Rooks {
		fmt.Fprintf(&b, ", %v %d", eval.RookFile(f), n)
	}
	b.WriteString("\n")
	return b.String()
}
