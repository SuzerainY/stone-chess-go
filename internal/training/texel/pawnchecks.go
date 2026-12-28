package texel

import (
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

var unopposedBelowOpposed = [...][2]eval.PawnDefect{
	{eval.IsolatedUnopposed, eval.IsolatedOpposed},
	{eval.BackwardUnopposed, eval.BackwardOpposed},
}

func pawnDefect(w *eval.Weights, h int, d eval.PawnDefect) int {
	mg, eg := eval.PawnDefectWeights(d)
	return w[[numHalves]int{mg, eg}[h]]
}

func ordersThePawnDefects(in *checkInput) (bool, error) {
	ok := true
	for d := range eval.NumPawnDefects {
		for h := range numHalves {
			ok = ok && pawnDefect(in.fitted, h, d) <= 0
		}
	}
	for _, pair := range unopposedBelowOpposed {
		ok = ok && pawnDefect(in.fitted, middlegame, pair[0]) <= pawnDefect(in.fitted, middlegame, pair[1])
	}
	return ok, nil
}

func DescribePawnDefects(seen *Occupancy) string {
	var b strings.Builder
	b.WriteString("sides showing each pawn defect")
	for d, n := range seen.Weak {
		fmt.Fprintf(&b, ", %v %d", eval.PawnDefect(d), n)
	}
	b.WriteString("\n")
	return b.String()
}
