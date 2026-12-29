package depthgain

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
)

type estimate struct {
	n, gain, beyond, share float64
}

type weighted struct {
	all   cellSums
	types typeSums
}

func (s *sums) addWeighted(x sums, w float64) {
	s.n += w * x.n
	s.gain += w * x.gain
}

func (h *halfTally) weigh(w *tagreport.Weights, tags []positiontags.Tag, out *weighted) {
	*out = weighted{}
	for b, weight := range w {
		if weight == 0 {
			continue
		}
		for c := range Cells {
			out.all[c].addWeighted(h.all[b][c], weight)
			for _, t := range tags {
				out.types[c][t].addWeighted(h.types[b][c][t], weight)
			}
		}
	}
}

func (x *weighted) positions() sums {
	var total sums
	for _, cell := range x.all {
		total.addWeighted(cell, 1)
	}
	return total
}

func (x *weighted) estimate(t positiontags.Tag) estimate {
	var e estimate
	var matched, beyond float64
	for c := range Cells {
		mine, all := x.types[c][t], x.all[c]
		others := all.n - mine.n
		compared := float64(indicator(others > 0))
		matched += compared * mine.n
		beyond += compared * (mine.gain - mine.n*(all.gain-mine.gain)/max(others, 1))
		e.n += mine.n
		e.gain += mine.gain
		e.share += mine.n * mine.n / max(all.n, 1)
	}
	e.gain /= e.n
	e.beyond = beyond / matched
	e.share /= e.n
	return e
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
