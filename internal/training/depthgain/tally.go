package depthgain

import (
	"math/bits"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
)

const (
	SwingBins = 1 << 12
	overall   = positiontags.NumTags
)

type sums struct {
	n, gain float64
}

type cellSums [Cells]sums

type typeSums [Cells][positiontags.NumTags]sums

type halfTally struct {
	all      [tagreport.Buckets]cellSums
	types    [tagreport.Buckets]typeSums
	specific map[positiontags.Set]int
}

type sideSums struct {
	n, gain, change float64
	swing           [SwingBins]sums
}

type Tally struct {
	halves [NumHalves]halfTally
	side   [positiontags.NumTags + 1]sideSums
}

func NewTally() *Tally {
	t := &Tally{}
	for h := range t.halves {
		t.halves[h].specific = map[positiontags.Set]int{}
	}
	return t
}

func (s *sums) add(gain float64) {
	s.n++
	s.gain += gain
}

func (s *sideSums) add(gain, change float64, bin int) {
	s.n++
	s.gain += gain
	s.change += change
	s.swing[bin].add(gain)
}

func swingBin(swing float64) int {
	return min(int(swing*SwingBins), SwingBins-1)
}

func (t *Tally) Add(p *Position) {
	h := &t.halves[HalfOf(p.Game)]
	b, c := tagreport.BucketOf(p.Game), cellOf(p.Tags)
	gain, change, bin := p.Labels.gain(), p.Labels.change(), swingBin(p.Swing)
	specific := p.Tags.Specific()
	h.all[b][c].add(gain)
	h.specific[specific]++
	t.side[overall].add(gain, change, bin)
	for s := uint64(specific); s != 0; s &= s - 1 {
		tag := bits.TrailingZeros64(s)
		h.types[b][c][tag].add(gain)
		t.side[tag].add(gain, change, bin)
	}
}
