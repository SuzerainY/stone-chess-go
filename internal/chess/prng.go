package chess

type splitMix uint64

const (
	splitMixIncrement = 0x9e3779b97f4a7c15
	splitMixMultiply1 = 0xbf58476d1ce4e5b9
	splitMixMultiply2 = 0x94d049bb133111eb
)

func (s *splitMix) next() uint64 {
	*s += splitMixIncrement
	z := uint64(*s)
	z = (z ^ z>>30) * splitMixMultiply1
	z = (z ^ z>>27) * splitMixMultiply2
	return z ^ z>>31
}

func (s *splitMix) sparse() uint64 {
	a, b, c := s.next(), s.next(), s.next()
	return a & b & c
}
