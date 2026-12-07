package chess

const oppositeDirection = NumDirections / 2

type squarePairTable [NumSquares][NumSquares]Bitboard

var lines = newLines()

type lineTables struct {
	between, line squarePairTable
}

func Between(a, b Square) Bitboard {
	return lines.between[a&squareMask][b&squareMask]
}

func Line(a, b Square) Bitboard {
	return lines.line[a&squareMask][b&squareMask]
}

func newLines() lineTables {
	var t lineTables
	for a := range NoSquare {
		for d := range Direction(NumDirections) {
			t.addRay(a, d)
		}
	}
	return t
}

func (t *lineTables) addRay(a Square, d Direction) {
	origin := a.Bitboard()
	full := origin | ray(origin, d) | ray(origin, d^oppositeDirection)
	var passed Bitboard
	for b := origin.Shift(d); b != 0; b = b.Shift(d) {
		t.between[a][b.LSB()] = passed
		t.line[a][b.LSB()] = full
		passed |= b
	}
}

func ray(origin Bitboard, d Direction) Bitboard {
	var r Bitboard
	for b := origin.Shift(d); b != 0; b = b.Shift(d) {
		r |= b
	}
	return r
}
