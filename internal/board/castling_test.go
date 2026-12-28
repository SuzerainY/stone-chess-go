package board

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestStandardLayoutRuleIndexIsTheRightsBit(t *testing.T) {
	for i, c := range castlingRightsInFENOrder {
		if c.right != 1<<i {
			t.Errorf("right %q is %04b at index %d, want bit %d", c.letter, c.right, i, i)
		}
		if got := standardLayout.ruleFor(c.rookSquare); got != &standardLayout.rules[i] {
			t.Errorf("the rook on %v finds rule %+v, want rule %d", c.rookSquare, *got, i)
		}
	}
}

func TestStandardLayoutHasTheStandardCastlingSquares(t *testing.T) {
	want := [numCastlingRights]castlingRule{
		{chess.E1, chess.H1, chess.G1, chess.F1, squares(chess.F1, chess.G1), squares(chess.F1, chess.G1)},
		{chess.E1, chess.A1, chess.C1, chess.D1, squares(chess.B1, chess.C1, chess.D1), squares(chess.C1, chess.D1)},
		{chess.E8, chess.H8, chess.G8, chess.F8, squares(chess.F8, chess.G8), squares(chess.F8, chess.G8)},
		{chess.E8, chess.A8, chess.C8, chess.D8, squares(chess.B8, chess.C8, chess.D8), squares(chess.C8, chess.D8)},
	}
	if standardLayout.rules != want {
		t.Fatalf("standard rules %+v, want %+v", standardLayout.rules, want)
	}
}

func TestStandardLayoutLosesRightsOnlyOnTheKingAndRookSquares(t *testing.T) {
	want := map[chess.Square]CastlingRights{
		chess.E1: WhiteKingside | WhiteQueenside, chess.H1: WhiteKingside, chess.A1: WhiteQueenside,
		chess.E8: BlackKingside | BlackQueenside, chess.H8: BlackKingside, chess.A8: BlackQueenside,
	}
	for sq := range chess.Square(chess.NumSquares) {
		if got := standardLayout.lost[sq]; got != want[sq] {
			t.Errorf("a move touching %v loses %04b, want %04b", sq, got, want[sq])
		}
	}
}

func TestCastlingIsTheKingTakingItsOwnRook(t *testing.T) {
	cases := []struct {
		fen, uci   string
		king, rook chess.Square
	}{
		{castlingFEN, "e1g1", chess.E1, chess.H1},
		{castlingFEN, "e1c1", chess.E1, chess.A1},
		{blackCastlingFEN, "e8g8", chess.E8, chess.H8},
		{blackCastlingFEN, "e8c8", chess.E8, chess.A8},
	}
	for _, c := range cases {
		p := mustParse(t, c.fen)
		if got, want := findMove(t, &p, c.uci), chess.NewMove(c.king, c.rook, chess.Castling); got != want {
			t.Errorf("%s is %#04x, want the king on %v taking the rook on %v (%#04x)", c.uci, got, c.king, c.rook, want)
		}
	}
}

func TestCastlingKeepsTheHalfmoveClockAndCapturesNothing(t *testing.T) {
	for _, uci := range []string{"e1g1", "e1c1"} {
		p := mustParse(t, "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 7 12")
		before := p
		m := findMove(t, &p, uci)
		u := p.Make(m)
		if p.halfmove != 8 || u.captured != chess.NoPiece {
			t.Errorf("%s: halfmove clock %d and captured %v, want 8 and nothing", uci, p.halfmove, u.captured)
		}
		p.Unmake(m, u)
		if p != before {
			t.Errorf("%s: unmake gives %q", uci, p.FEN())
		}
	}
}
