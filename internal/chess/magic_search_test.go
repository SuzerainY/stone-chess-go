package chess

import (
	"math/bits"
	"testing"
)

const (
	magicSeed         = 0x5d1c5c0ffee
	maxBlockerSubsets = 1 << 12
	minTopByteBits    = 6
	topByteShift      = 56
)

type magicSearch struct {
	occupancies [maxBlockerSubsets]Bitboard
	attacks     [maxBlockerSubsets]Bitboard
	slots       [maxBlockerSubsets]Bitboard
	stamps      [maxBlockerSubsets]uint32
	trial       uint32
	rng         SplitMix
}

func sparse(rng *SplitMix) uint64 {
	a, b, c := rng.Next(), rng.Next(), rng.Next()
	return a & b & c
}

func TestSparseValuesHaveFewBitsSet(t *testing.T) {
	const samples, maxMeanBits = 1000, 12
	rng := SplitMix(1)
	total := 0
	for range samples {
		total += bits.OnesCount64(sparse(&rng))
	}
	if mean := total / samples; mean > maxMeanBits {
		t.Fatalf("sparse values have %d bits set on average, want at most %d", mean, maxMeanBits)
	}
}

func searchFactors(rng SplitMix) ([NumSquares]uint64, [NumSquares]uint64) {
	s := &magicSearch{rng: rng}
	var rook, bishop [NumSquares]uint64
	for sq := range Square(NumSquares) {
		rook[sq] = s.find(sq, rookDirections)
	}
	for sq := range Square(NumSquares) {
		bishop[sq] = s.find(sq, bishopDirections)
	}
	return rook, bishop
}

func (s *magicSearch) find(sq Square, directions []Direction) uint64 {
	m := magic{mask: blockerMask(sq, directions)}
	m.shift = uint8(NumSquares - m.mask.Count())
	n := s.enumerate(sq, m.mask, directions)
	for {
		m.factor = s.candidate(m.mask)
		if s.fits(&m, n) {
			return m.factor
		}
	}
}

func (s *magicSearch) enumerate(sq Square, mask Bitboard, directions []Direction) int {
	n := 1 << mask.Count()
	var sub Bitboard
	for i := range n {
		s.occupancies[i] = sub
		s.attacks[i] = slide(sq, sub, directions)
		sub = (sub - mask) & mask
	}
	return n
}

func (s *magicSearch) candidate(mask Bitboard) uint64 {
	for {
		factor := sparse(&s.rng)
		if bits.OnesCount64(uint64(mask)*factor>>topByteShift) >= minTopByteBits {
			return factor
		}
	}
}

func (s *magicSearch) fits(m *magic, n int) bool {
	s.trial++
	for i := range n {
		idx := m.slot(s.occupancies[i])
		if s.stamps[idx] != s.trial {
			s.stamps[idx] = s.trial
			s.slots[idx] = s.attacks[i]
			continue
		}
		if s.slots[idx] != s.attacks[i] {
			return false
		}
	}
	return true
}

func TestTheFixedSeedSearchReproducesTheStoredFactors(t *testing.T) {
	rook, bishop := searchFactors(magicSeed)
	for sq := range Square(NumSquares) {
		if rook[sq] != rookFactors[sq] {
			t.Errorf("rook on %v: search finds %#016x, stored %#016x", sq, rook[sq], rookFactors[sq])
		}
		if bishop[sq] != bishopFactors[sq] {
			t.Errorf("bishop on %v: search finds %#016x, stored %#016x", sq, bishop[sq], bishopFactors[sq])
		}
	}
}

func BenchmarkMagicSearch(b *testing.B) {
	for b.Loop() {
		searchFactors(magicSeed)
	}
}
