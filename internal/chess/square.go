package chess

type (
	Square uint8
	File   uint8
	Rank   uint8
)

const (
	NumSquares = 64
	NumFiles   = 8
	NumRanks   = 8
)

const (
	FileA File = iota
	FileB
	FileC
	FileD
	FileE
	FileF
	FileG
	FileH
)

const (
	Rank1 Rank = iota
	Rank2
	Rank3
	Rank4
	Rank5
	Rank6
	Rank7
	Rank8
)

const (
	A1 Square = iota
	B1
	C1
	D1
	E1
	F1
	G1
	H1
	A2
	B2
	C2
	D2
	E2
	F2
	G2
	H2
	A3
	B3
	C3
	D3
	E3
	F3
	G3
	H3
	A4
	B4
	C4
	D4
	E4
	F4
	G4
	H4
	A5
	B5
	C5
	D5
	E5
	F5
	G5
	H5
	A6
	B6
	C6
	D6
	E6
	F6
	G6
	H6
	A7
	B7
	C7
	D7
	E7
	F7
	G7
	H7
	A8
	B8
	C8
	D8
	E8
	F8
	G8
	H8
)

const (
	fileBits        = 3
	squareNameBytes = 2
	squareNames     = "a1b1c1d1e1f1g1h1" + "a2b2c2d2e2f2g2h2" + "a3b3c3d3e3f3g3h3" + "a4b4c4d4e4f4g4h4" +
		"a5b5c5d5e5f5g5h5" + "a6b6c6d6e6f6g6h6" + "a7b7c7d7e7f7g7h7" + "a8b8c8d8e8f8g8h8"
)

func NewSquare(f File, r Rank) Square {
	return Square(r)<<fileBits | Square(f)
}

func (sq Square) File() File {
	return File(sq & (NumFiles - 1))
}

func (sq Square) Rank() Rank {
	return Rank(sq >> fileBits)
}

func (sq Square) String() string {
	i := int(sq) * squareNameBytes
	return squareNames[i : i+squareNameBytes]
}
