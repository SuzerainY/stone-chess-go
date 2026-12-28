package notation

import (
	"errors"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

func TestEveryLegalMovesUCITextParsesBack(t *testing.T) {
	fens := []string{startFEN, castlingFEN, enPassantFEN, promotionFEN, kiwipeteFEN, underpromoFEN}
	for _, fen := range fens {
		p := position(t, fen)
		var list board.MoveList
		p.GenerateLegal(&list)
		for _, m := range list.Moves() {
			if got, err := ParseUCI(&p, m.String()); err != nil || got != m {
				t.Errorf("%s: ParseUCI(%q) = %v, %v; want %v", fen, m.String(), got, err, m)
			}
		}
	}
}

func TestParseUCIRejectsTextThatIsNotALegalMove(t *testing.T) {
	cases := []struct {
		name, fen, text string
	}{
		{"illegal move", startFEN, "e2e5"},
		{"null move", startFEN, "0000"},
		{"no promotion piece", promotionFEN, "e7e8"},
		{"upper-case promotion", promotionFEN, "e7e8Q"},
		{"san", startFEN, "e4"},
		{"king takes rook", castlingFEN, "e1h1"},
		{"empty", startFEN, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := position(t, c.fen)
			if m, err := ParseUCI(&p, c.text); !errors.Is(err, ErrNoSuchMove) {
				t.Errorf("ParseUCI(%q) = %v, %v; want ErrNoSuchMove", c.text, m, err)
			}
		})
	}
}

func FuzzParseUCI(f *testing.F) {
	for _, seed := range []string{"e2e4", "e1g1", "e7e8q", "0000", "", "a1a1", "e2e4 "} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		for _, fen := range []string{kiwipeteFEN, promotionFEN} {
			p := position(t, fen)
			m, err := ParseUCI(&p, text)
			switch {
			case err != nil && !errors.Is(err, ErrNoSuchMove):
				t.Fatalf("%s: ParseUCI(%q) error %v wraps no sentinel", fen, text, err)
			case err == nil && m.String() != text:
				t.Fatalf("%s: ParseUCI(%q) = %v, which writes %q", fen, text, m, m.String())
			}
		}
	})
}
