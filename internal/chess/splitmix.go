package chess

import "math/bits"

type SplitMix uint64

const (
	splitMixIncrement = 0x9e3779b97f4a7c15
	splitMixMultiply1 = 0xbf58476d1ce4e5b9
	splitMixMultiply2 = 0x94d049bb133111eb
)

func (s *SplitMix) Next() uint64 {
	*s += splitMixIncrement
	z := uint64(*s)
	z = (z ^ z>>30) * splitMixMultiply1
	z = (z ^ z>>27) * splitMixMultiply2
	return z ^ z>>31
}

func NumberedSplitMix(seed, number uint64) SplitMix {
	seeds := SplitMix(seed)
	numbered := SplitMix(seeds.Next() + number)
	return SplitMix(numbered.Next())
}

func (s *SplitMix) Below(n int) int {
	index, _ := bits.Mul64(s.Next(), uint64(n))
	return int(index)
}
