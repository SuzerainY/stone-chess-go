package chess

import "math/bits"

const (
	magicSeed         = 0x5d1c5c0ffee
	attackTableBits   = 17
	attackTableSize   = 1 << attackTableBits
	attackIndexMask   = attackTableSize - 1
	maxBlockerSubsets = 1 << 12
	minTopByteBits    = 6
	topByteShift      = 56
	shiftMask         = 63
)

type magic struct {
	mask   Bitboard
	factor uint64
	offset uint32
	shift  uint8
}

type sliderTables struct {
	rook    [squareTableSize]magic
	bishop  [squareTableSize]magic
	attacks [attackTableSize]Bitboard
	used    uint32
}

type slider struct {
	magics     *[squareTableSize]magic
	directions []Direction
}

var sliders = newSliderTables()

func RookAttacks(sq Square, occ Bitboard) Bitboard {
	return sliders.attacks[sliders.rook[sq].index(occ)&attackIndexMask]
}

func BishopAttacks(sq Square, occ Bitboard) Bitboard {
	return sliders.attacks[sliders.bishop[sq].index(occ)&attackIndexMask]
}

func (m *magic) slot(occ Bitboard) uint32 {
	return uint32(uint64(occ&m.mask) * m.factor >> (m.shift & shiftMask))
}

func (m *magic) index(occ Bitboard) uint32 {
	return m.offset + m.slot(occ)
}

func newSliderTables() *sliderTables {
	t := new(sliderTables)
	s := &magicSearch{rng: magicSeed}
	for _, sl := range []slider{
		{&t.rook, []Direction{North, East, South, West}},
		{&t.bishop, []Direction{NorthEast, SouthEast, SouthWest, NorthWest}},
	} {
		for sq := range Square(NumSquares) {
			sl.magics[sq] = t.add(s, sq, sl.directions)
		}
	}
	return t
}

func (t *sliderTables) add(s *magicSearch, sq Square, directions []Direction) magic {
	m := magic{mask: blockerMask(sq, directions), offset: t.used}
	m.shift = uint8(NumSquares - m.mask.Count())
	n := s.enumerate(sq, m.mask, directions)
	s.find(&m, n, t.attacks[t.used:t.used+uint32(n)])
	t.used += uint32(n)
	return m
}

type magicSearch struct {
	occupancies [maxBlockerSubsets]Bitboard
	attacks     [maxBlockerSubsets]Bitboard
	stamps      [maxBlockerSubsets]uint32
	trial       uint32
	rng         splitMix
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

func (s *magicSearch) find(m *magic, n int, slots []Bitboard) {
	for {
		m.factor = s.candidate(m.mask)
		if s.fits(m, n, slots) {
			return
		}
	}
}

func (s *magicSearch) candidate(mask Bitboard) uint64 {
	for {
		factor := s.rng.sparse()
		if bits.OnesCount64(uint64(mask)*factor>>topByteShift) >= minTopByteBits {
			return factor
		}
	}
}

func (s *magicSearch) fits(m *magic, n int, slots []Bitboard) bool {
	s.trial++
	for i := range n {
		idx := m.slot(s.occupancies[i])
		if s.stamps[idx] != s.trial {
			s.stamps[idx] = s.trial
			slots[idx] = s.attacks[i]
			continue
		}
		if slots[idx] != s.attacks[i] {
			return false
		}
	}
	return true
}

func slide(sq Square, occ Bitboard, directions []Direction) Bitboard {
	var attacks Bitboard
	for _, d := range directions {
		for b := sq.Bitboard().Shift(d); b != 0; b = (b &^ occ).Shift(d) {
			attacks |= b
		}
	}
	return attacks
}

func blockerMask(sq Square, directions []Direction) Bitboard {
	edges := (Rank1.Bitboard()|Rank8.Bitboard())&^sq.Rank().Bitboard() |
		(FileA.Bitboard()|FileH.Bitboard())&^sq.File().Bitboard()
	return slide(sq, 0, directions) &^ edges
}
