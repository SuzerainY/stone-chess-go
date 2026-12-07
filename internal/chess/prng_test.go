package chess

import (
	"math/bits"
	"testing"
)

func TestSplitMixMatchesThePublishedSequenceFromSeedZero(t *testing.T) {
	var s splitMix
	for i, want := range []uint64{0xe220a8397b1dcdaf, 0x6e789e6aa1b965f4, 0x06c45d188009454f} {
		if got := s.next(); got != want {
			t.Fatalf("output %d = %#016x, want %#016x", i, got, want)
		}
	}
}

func TestSparseValuesHaveFewBitsSet(t *testing.T) {
	const samples, maxMeanBits = 1000, 12
	s := splitMix(1)
	total := 0
	for range samples {
		total += bits.OnesCount64(s.sparse())
	}
	if mean := total / samples; mean > maxMeanBits {
		t.Fatalf("sparse values have %d bits set on average, want at most %d", mean, maxMeanBits)
	}
}
