package chess

import "math/bits"

type Bitboard uint64

const (
	fileABits Bitboard = 0x0101010101010101
	rank1Bits Bitboard = 0xff
)

func (sq Square) Bitboard() Bitboard {
	return 1 << sq
}

func (f File) Bitboard() Bitboard {
	return fileABits << f
}

func (r Rank) Bitboard() Bitboard {
	return rank1Bits << (r * NumFiles)
}

func (b Bitboard) Has(sq Square) bool {
	return b&sq.Bitboard() != 0
}

func (b Bitboard) Count() int {
	return bits.OnesCount64(uint64(b))
}

func (b Bitboard) LSB() Square {
	return Square(bits.TrailingZeros64(uint64(b)))
}

func (b *Bitboard) PopLSB() Square {
	sq := b.LSB()
	*b &= *b - 1
	return sq
}

const DarkSquares Bitboard = 0xaa55aa55aa55aa55
