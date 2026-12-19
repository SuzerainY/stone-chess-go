package texel

import (
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const (
	thinCountDrift = 20
	mobilityDip    = 5
	trapGap        = 25
	farFromTypical = 2
)

var (
	trappedCounts = [...]int{0, 1}
	trappable     = [...]chess.PieceType{chess.Knight, chess.Bishop}
	farMarks      = map[bool]string{false: "", true: " far"}
	mobilitySpans = [chess.NumPieceTypes][numHalves]int{
		chess.Knight: {100, 100}, chess.Bishop: {100, 100}, chess.Rook: {80, 120}, chess.Queen: {80, 120},
	}
)

func mobility(w *eval.Weights, h int, pt chess.PieceType, count int) int {
	return w[mobilityIndex(h, pt, count)]
}

func thinCount(in *checkInput, pt chess.PieceType, count int) bool {
	return in.seen.Mobility[pt][count] < thinSquare
}

func keepsThinCounts(in *checkInput) (bool, error) {
	ok := true
	for _, pt := range mobilePieces {
		for count := range eval.MobilityCounts(pt) {
			ok = ok && (!thinCount(in, pt, count) || countStaysNear(in, pt, count))
		}
	}
	return ok, nil
}

func countStaysNear(in *checkInput, pt chess.PieceType, count int) bool {
	for h := range numHalves {
		if d := mobility(in.fitted, h, pt, count) - mobility(in.start, h, pt, count); max(d, -d) > thinCountDrift {
			return false
		}
	}
	return true
}

func risesWithMobility(in *checkInput) (bool, error) {
	ok := true
	for _, pt := range mobilePieces {
		for h := range numHalves {
			ok = ok && tableRises(in, h, pt)
		}
	}
	return ok, nil
}

func tableRises(in *checkInput, h int, pt chess.PieceType) bool {
	for count := 1; count < eval.MobilityCounts(pt); count++ {
		dip := mobility(in.fitted, h, pt, count-1) - mobility(in.fitted, h, pt, count)
		sparse := thinCount(in, pt, count-1) || thinCount(in, pt, count)
		if dip > 0 && (dip > mobilityDip || !sparse) {
			return false
		}
	}
	return true
}

func penalisesTrappedMinors(in *checkInput) (bool, error) {
	ok := true
	for _, pt := range trappable {
		for h := range numHalves {
			typical := mobility(in.fitted, h, pt, eval.MobilityReference(pt))
			for _, count := range trappedCounts {
				ok = ok && mobility(in.fitted, h, pt, count) <= typical-trapGap
			}
		}
	}
	return ok, nil
}

func boundsMobilitySpans(in *checkInput) (bool, error) {
	ok := true
	for _, pt := range mobilePieces {
		for h := range numHalves {
			ok = ok && tableSpan(in.fitted, h, pt) <= mobilitySpans[pt][h]
		}
	}
	return ok, nil
}

func tableSpan(w *eval.Weights, h int, pt chess.PieceType) int {
	low, high := mobility(w, h, pt, 0), mobility(w, h, pt, 0)
	for count := range eval.MobilityCounts(pt) {
		low, high = min(low, mobility(w, h, pt, count)), max(high, mobility(w, h, pt, count))
	}
	return high - low
}

func MeanMobility(seen *Occupancy, pt chess.PieceType) float64 {
	pieces, sum := 0, 0
	for count, n := range seen.Mobility[pt][:eval.MobilityCounts(pt)] {
		pieces, sum = pieces+n, sum+n*count
	}
	return float64(sum) / float64(max(pieces, 1))
}

func DescribeMobility(seen *Occupancy) string {
	var b strings.Builder
	for _, pt := range mobilePieces {
		mean, reference := MeanMobility(seen, pt), eval.MobilityReference(pt)
		far := farMarks[max(mean-float64(reference), float64(reference)-mean) > farFromTypical]
		fmt.Fprintf(&b, "mobility %s mean %.2f reference %d%s\n",
			strings.ToLower(pieceNames[pt]), mean, reference, far)
	}
	return b.String()
}
