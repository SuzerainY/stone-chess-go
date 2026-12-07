package chess

import "testing"

func TestSplitMixMatchesThePublishedSequenceFromSeedZero(t *testing.T) {
	var s SplitMix
	for i, want := range []uint64{0xe220a8397b1dcdaf, 0x6e789e6aa1b965f4, 0x06c45d188009454f} {
		if got := s.Next(); got != want {
			t.Fatalf("output %d = %#016x, want %#016x", i, got, want)
		}
	}
}
