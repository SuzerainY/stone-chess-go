package texel

import (
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	thinDangerDrift = 20
	dangerDip       = 5
	dangerCeiling   = 400
	firstReviewed   = 8
	lastReviewed    = 15
	reviewShare     = 2
)

func danger(w *eval.Weights, units int) int {
	return w[eval.DangerWeight(units)]
}

func thinBucket(in *checkInput, units int) bool {
	return in.seen.Danger[units] < thinSquare
}

func keepsThinBuckets(in *checkInput) (bool, error) {
	ok := true
	for units := range eval.DangerEntries() {
		d := danger(in.fitted, units) - danger(in.start, units)
		ok = ok && (!thinBucket(in, units) || max(d, -d) <= thinDangerDrift)
	}
	return ok, nil
}

func risesWithDanger(in *checkInput) (bool, error) {
	for units := 1; units < eval.DangerEntries(); units++ {
		dip := danger(in.fitted, units-1) - danger(in.fitted, units)
		sparse := thinBucket(in, units-1) || thinBucket(in, units)
		if dip > 0 && (dip > dangerDip || !sparse) {
			return false, nil
		}
	}
	return true, nil
}

func capsTheGreatestDanger(in *checkInput) (bool, error) {
	return danger(in.fitted, eval.DangerEntries()-1) <= dangerCeiling, nil
}

func DangerReviews(fitted, start *eval.Weights) string {
	var b strings.Builder
	for units := firstReviewed; units <= lastReviewed; units++ {
		if was, now := danger(start, units), danger(fitted, units); reviewShare*now < was {
			fmt.Fprintf(&b, "review danger#%d: %d from %d, below half\n", units, now, was)
		}
	}
	return b.String()
}

func DescribeDanger(seen *Occupancy) string {
	var b strings.Builder
	b.WriteString("danger seen")
	for units, n := range seen.Danger {
		fmt.Fprintf(&b, " %d:%d", units, n)
	}
	b.WriteString("\n")
	return b.String()
}
