package chess

const (
	attackTableBits = 17
	attackTableSize = 1 << attackTableBits
	attackIndexMask = attackTableSize - 1
	shiftMask       = 63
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
	factors    *[NumSquares]uint64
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

func newSliderTables() sliderTables {
	var t sliderTables
	for _, s := range []slider{
		{&t.rook, &rookFactors, []Direction{North, East, South, West}},
		{&t.bishop, &bishopFactors, []Direction{NorthEast, SouthEast, SouthWest, NorthWest}},
	} {
		for sq := range Square(NumSquares) {
			s.magics[sq] = t.add(sq, s.directions, s.factors[sq])
		}
	}
	return t
}

func (t *sliderTables) add(sq Square, directions []Direction, factor uint64) magic {
	m := magic{mask: blockerMask(sq, directions), factor: factor, offset: t.used}
	m.shift = uint8(NumSquares - m.mask.Count())
	subsets := 1 << m.mask.Count()
	var occ Bitboard
	for range subsets {
		t.attacks[m.index(occ)&attackIndexMask] = slide(sq, occ, directions)
		occ = (occ - m.mask) & m.mask
	}
	t.used += uint32(subsets)
	return m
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
