package tagreport

import (
	"math/bits"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

const (
	phaseBands = 4
	menBuckets = 3
	phaseMask  = 1<<phaseBands - 1
	menMask    = 1<<menBuckets - 1
)

type tagCounts [positiontypes.NumTags]int

type valueSums struct {
	positions [Buckets]int
	sum       [Buckets]float64
	tags      [Buckets]tagCounts
	tagSums   [Buckets][positiontypes.NumTags]float64
}

type Tally struct {
	positions [Buckets]int
	tags      [Buckets]tagCounts
	pairs     [positiontypes.NumTags]tagCounts
	untagged  [phaseBands][menBuckets]int
	values    valueSums
}

func (t *Tally) Add(bucket int, s positiontypes.Set) {
	t.positions[bucket]++
	for b := uint64(s); b != 0; b &= b - 1 {
		a := bits.TrailingZeros64(b)
		t.tags[bucket][a]++
		for rest := b & (b - 1); rest != 0; rest &= rest - 1 {
			t.pairs[a][bits.TrailingZeros64(rest)]++
		}
	}
	untagged := indicator(s.Specific() == 0)
	t.untagged[phaseBand(s)][menBucket(s)] += untagged
}

func (t *Tally) AddValue(bucket int, s positiontypes.Set, v float64) {
	values := &t.values
	values.positions[bucket]++
	values.sum[bucket] += v
	for b := uint64(s); b != 0; b &= b - 1 {
		a := bits.TrailingZeros64(b)
		values.tags[bucket][a]++
		values.tagSums[bucket][a] += v
	}
}

func phaseBand(s positiontypes.Set) int {
	return bits.TrailingZeros64(uint64(s>>positiontypes.PhasePawnEnding) & phaseMask)
}

func menBucket(s positiontypes.Set) int {
	return bits.TrailingZeros64(uint64(s>>positiontypes.Men2To5) & menMask)
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
