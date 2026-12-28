package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestMopUpAppliesOnlyAgainstABareKingWithMatingMaterial(t *testing.T) {
	tests := []struct {
		name     string
		fen      string
		applies  bool
		attacker chess.Color
	}{
		{"queen", "8/8/8/3k4/8/8/7Q/4K3 w - - 0 1", true, chess.White},
		{"rook for Black", "4k3/8/8/8/8/8/8/r3K3 w - - 0 1", true, chess.Black},
		{"bishops on both colours", "8/8/8/3k4/8/8/8/2B1KB2 w - - 0 1", true, chess.White},
		{"bishop and knight", "7k/8/8/8/8/8/8/2B1KN2 w - - 0 1", true, chess.White},
		{"rook with pawns", "4k3/8/8/8/8/8/PP6/R3K3 w - - 0 1", true, chess.White},
		{"bishops on one colour", "8/8/8/3k4/8/4B3/8/2B1K3 w - - 0 1", false, chess.White},
		{"two knights", "8/8/8/3k4/8/8/8/1N2K1N1 w - - 0 1", false, chess.White},
		{"pawns only", "4k3/8/8/8/8/8/PP6/4K3 w - - 0 1", false, chess.White},
		{"the defender has a pawn", "4k3/7p/8/8/8/8/8/R3K3 w - - 0 1", false, chess.White},
		{"bare kings", "4k3/8/8/8/8/8/8/4K3 w - - 0 1", false, chess.White},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			attacker, applies := mopUpAttacker(&p)
			if applies != tt.applies || applies && attacker != tt.attacker || MopUpApplies(&p) != tt.applies {
				t.Fatalf("mopUpAttacker = %v, %v, want %v, %v", attacker, applies, tt.attacker, tt.applies)
			}
		})
	}
}

func TestMopUpRewardsTheEdgeAndCloseKings(t *testing.T) {
	edge, centre := mustParse(t, "k7/8/8/8/8/8/7Q/4K3 w - - 0 1"), mustParse(t, "8/8/8/3k4/8/8/7Q/4K3 w - - 0 1")
	if mopUp(&edge, chess.White) <= mopUp(&centre, chess.White) {
		t.Fatal("the bare king on the edge is not worth more than in the centre")
	}
	near, far := mustParse(t, "4k3/8/4K3/8/8/8/8/R7 w - - 0 1"), mustParse(t, "4k3/8/8/8/8/8/8/R3K3 w - - 0 1")
	if got, want := mopUp(&near, chess.White)-mopUp(&far, chess.White), 5*mopUpCloseness; got != want {
		t.Fatalf("kings five squares closer gain %d, want %d", got, want)
	}
}

func TestKnightAndBishopMopUpDrivesTheKingToTheBishopsCorner(t *testing.T) {
	tests := []struct {
		name     string
		fen      string
		distance int
	}{
		{"dark bishop, king on h8", "7k/8/8/8/8/8/8/2B1KN2 w - - 0 1", 0},
		{"dark bishop, king on a8", "k7/8/8/8/8/8/8/2B1KN2 w - - 0 1", 7},
		{"light bishop, king on a8", "k7/8/8/8/8/8/8/3BKN2 w - - 0 1", 0},
		{"dark bishop, king on d5", "8/8/8/3k4/8/8/8/2B1KN2 w - - 0 1", 7},
		{"dark bishop, king on g6", "8/8/6k1/8/8/8/8/2B1KN2 w - - 0 1", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			bishop, ok := loneBishopWithKnight(&p, chess.White)
			if !ok {
				t.Fatal("the knight and bishop are not recognised")
			}
			if got := bishopCornerDistance(kingSquare(&p, chess.Black), bishop); got != tt.distance {
				t.Fatalf("distance to the bishop's nearer corner = %d, want %d", got, tt.distance)
			}
		})
	}
}

func TestTheCornerTermNeedsExactlyKnightAndBishop(t *testing.T) {
	for _, fen := range []string{
		"8/8/8/3k4/8/8/8/R1B1KN2 w - - 0 1",
		"8/8/8/3k4/8/8/8/2B1KNN1 w - - 0 1",
		"8/8/8/3k4/8/8/8/2B1KB2 w - - 0 1",
	} {
		p := mustParse(t, fen)
		if _, ok := loneBishopWithKnight(&p, chess.White); ok {
			t.Fatalf("%q is treated as knight and bishop alone", fen)
		}
	}
	p := mustParse(t, "8/8/8/3k4/8/8/PP6/2B1KN2 w - - 0 1")
	if _, ok := loneBishopWithKnight(&p, chess.White); !ok {
		t.Fatal("pawns beside the knight and bishop turn the corner term off")
	}
}
