package chess

import "testing"

var (
	rookDirections   = []Direction{North, East, South, West}
	bishopDirections = []Direction{NorthEast, SouthEast, SouthWest, NorthWest}
)

type sliderCase struct {
	name       string
	directions []Direction
	attacks    func(Square, Bitboard) Bitboard
}

var sliderCases = []sliderCase{
	{"rook", rookDirections, RookAttacks},
	{"bishop", bishopDirections, BishopAttacks},
}

func (c sliderCase) check(t *testing.T, sq Square, occ Bitboard) {
	t.Helper()
	if got, want := c.attacks(sq, occ), rayAttacks(sq, occ, c.directions); got != want {
		t.Fatalf("%s on %v with %#016x: %#016x, want %#016x", c.name, sq, uint64(occ), uint64(got), uint64(want))
	}
}

func rayAttacks(sq Square, occ Bitboard, directions []Direction) Bitboard {
	var b Bitboard
	for _, d := range directions {
		f, r := int(sq.File())+steps[d].file, int(sq.Rank())+steps[d].rank
		for ; onBoard(f, r); f, r = f+steps[d].file, r+steps[d].rank {
			to := NewSquare(File(f), Rank(r))
			b |= to.Bitboard()
			if occ.Has(to) {
				break
			}
		}
	}
	return b
}

func rayInterior(sq Square, directions []Direction) Bitboard {
	var b Bitboard
	for _, d := range directions {
		f, r := int(sq.File())+steps[d].file, int(sq.Rank())+steps[d].rank
		for ; onBoard(f+steps[d].file, r+steps[d].rank); f, r = f+steps[d].file, r+steps[d].rank {
			b |= NewSquare(File(f), Rank(r)).Bitboard()
		}
	}
	return b
}

func subsets(mask Bitboard) []Bitboard {
	all := []Bitboard{0}
	for sub := (0 - mask) & mask; sub != 0; sub = (sub - mask) & mask {
		all = append(all, sub)
	}
	return all
}

func TestBlockerMaskIsTheRayInteriorWithoutBoardEdges(t *testing.T) {
	for _, c := range sliderCases {
		for sq := range Square(NumSquares) {
			if got, want := blockerMask(sq, c.directions), rayInterior(sq, c.directions); got != want {
				t.Errorf("%s on %v: blocker mask %#016x, want %#016x", c.name, sq, uint64(got), uint64(want))
			}
		}
	}
}

func TestSliderAttacksMatchARayWalkForEveryBlockerSubset(t *testing.T) {
	for _, c := range sliderCases {
		for sq := range Square(NumSquares) {
			for _, occ := range subsets(rayInterior(sq, c.directions)) {
				c.check(t, sq, occ)
			}
		}
	}
}

func TestSliderAttacksIgnoreOccupancyOutsideTheBlockerMask(t *testing.T) {
	const samplesPerSquare = 2000
	rng := splitMix(1)
	for _, c := range sliderCases {
		for sq := range Square(NumSquares) {
			for range samplesPerSquare {
				c.check(t, sq, Bitboard(rng.next()))
			}
		}
	}
}

func TestSliderTablesUseOneEntryPerBlockerSubset(t *testing.T) {
	want := 0
	for _, c := range sliderCases {
		for sq := range Square(NumSquares) {
			want += 1 << rayInterior(sq, c.directions).Count()
		}
	}
	if int(sliders.used) != want || want > attackTableSize {
		t.Fatalf("tables use %d entries, want %d within %d", sliders.used, want, attackTableSize)
	}
}

func TestMagicSearchIsDeterministic(t *testing.T) {
	if again := newSliderTables(); *again != *sliders {
		t.Fatal("a second build of the slider tables differs from the first")
	}
}

func BenchmarkNewSliderTables(b *testing.B) {
	for b.Loop() {
		newSliderTables()
	}
}

type lookup struct {
	sq  Square
	occ Bitboard
}

func randomLookups() []lookup {
	const count = 1024
	rng := splitMix(2)
	l := make([]lookup, count)
	for i := range l {
		sq, a, b := rng.next(), rng.next(), rng.next()
		l[i] = lookup{Square(sq % NumSquares), Bitboard(a & b)}
	}
	return l
}

func BenchmarkRookAttacks(b *testing.B) {
	l := randomLookups()
	i := 0
	for b.Loop() {
		q := l[i&(len(l)-1)]
		RookAttacks(q.sq, q.occ)
		i++
	}
}

func BenchmarkBishopAttacks(b *testing.B) {
	l := randomLookups()
	i := 0
	for b.Loop() {
		q := l[i&(len(l)-1)]
		BishopAttacks(q.sq, q.occ)
		i++
	}
}
