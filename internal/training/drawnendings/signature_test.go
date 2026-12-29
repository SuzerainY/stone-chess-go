package drawnendings

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

func mustParse(t testing.TB, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestASignatureNamesTheStrongerSideFirstAsSyzygyNamesItsFiles(t *testing.T) {
	for _, c := range []struct {
		fen, want string
		men       int
		section   Section
		cap       int
	}{
		{"8/8/4k3/8/3P4/8/1R6/4K2r w - - 0 1", "KRPvKR", 5, UpToFiveMen, TypeCap},
		{"8/8/4k3/8/3p4/8/1r6/4K2R b - - 0 1", "KRPvKR", 5, UpToFiveMen, TypeCap},
		{"8/8/4k3/8/8/8/1BB5/4K2r w - - 0 1", "KBBvKR", 5, UpToFiveMen, TypeCap},
		{"8/8/4k3/8/8/8/1rr5/4K2Q w - - 0 1", "KRRvKQ", 5, UpToFiveMen, TypeCap},
		{"8/8/4k3/8/8/8/1n6/4K2B w - - 0 1", "KBvKN", 4, UpToFiveMen, TrivialTypeCap},
		{"8/8/4k3/8/8/8/1p6/4K2N w - - 0 1", "KNvKP", 4, UpToFiveMen, TrivialTypeCap},
		{"8/8/4k3/8/8/1pp5/8/4K2B w - - 0 1", "KBvKPP", 5, UpToFiveMen, TrivialTypeCap},
		{"8/8/4k3/8/8/1pp5/8/4K1NB w - - 0 1", "KBNvKPP", 6, SixOrSevenMen, TypeCap},
		{"8/8/4k3/8/8/1p4P1/8/4K2B w - - 0 1", "KBPvKP", 5, UpToFiveMen, TypeCap},
		{"8/8/4k3/8/8/8/1r6/4K2R w - - 0 1", "KRvKR", 4, UpToFiveMen, TrivialTypeCap},
		{"8/8/4k3/8/8/8/1b6/4K2B w - - 0 1", "KBvKB", 4, UpToFiveMen, TrivialTypeCap},
		{"8/8/4k3/8/8/8/1q6/4K2Q w - - 0 1", "KQvKQ", 4, UpToFiveMen, TrivialTypeCap},
		{"8/8/4k3/2p5/2P5/8/8/4K3 w - - 0 1", "KPvKP", 4, UpToFiveMen, TypeCap},
		{"8/8/4k3/8/8/8/8/4K3 w - - 0 1", "KvK", 2, UpToFiveMen, TrivialTypeCap},
		{"8/5p2/4k3/8/3P4/1P6/1R6/4K2r w - - 0 1", "KRPPvKRP", 7, SixOrSevenMen, TypeCap},
		{"8/8/4k3/8/8/8/1rn5/4K1NR w - - 0 1", "KRNvKRN", 6, SixOrSevenMen, TrivialTypeCap},
	} {
		p := mustParse(t, c.fen)
		s := SignatureOf(&p)
		if s.String() != c.want || s.Men() != c.men || s.Section() != c.section || TypeCapOf(s) != c.cap {
			t.Errorf("%s: %v, %d men, %v, cap %d; want %s, %d, %v, cap %d", c.fen, s, s.Men(), s.Section(),
				TypeCapOf(s), c.want, c.men, c.section, c.cap)
		}
	}
}

func TestAnEndingHasAtMostSevenMenAndNoCastlingRight(t *testing.T) {
	for _, c := range []struct {
		fen  string
		want bool
	}{
		{"8/5p2/4k3/8/3P4/1P6/1R6/4K2r w - - 0 1", true},
		{"8/5p2/4k3/8/3P4/1P6/1RP5/4K2r w - - 0 1", false},
		{"4k3/8/8/8/8/8/8/R3K3 w Q - 0 1", false},
		{"4k3/8/8/8/8/8/8/R3K3 w - - 0 1", true},
		{"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", false},
	} {
		p := mustParse(t, c.fen)
		if got := Ending(&p); got != c.want {
			t.Errorf("%s: ending %v, want %v", c.fen, got, c.want)
		}
	}
}
