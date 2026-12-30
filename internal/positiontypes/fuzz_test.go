package positiontypes

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

func FuzzOf(f *testing.F) {
	for _, e := range readExamples(f, "cases.txt") {
		f.Add(e.fen)
	}
	f.Fuzz(func(t *testing.T, fen string) {
		p, err := board.ParseFEN(fen)
		if err != nil || p.InCheck() {
			return
		}
		var tagger Tagger
		s := tagger.Of(&p)
		if fam, broken := familyRuleBroken(s); broken {
			t.Fatalf("%q: family %d broken by %q", fen, fam, s)
		}
		canonical := p.FEN()
		for _, other := range []string{colorFlipped(canonical), hiddenStateCleared(canonical)} {
			if got := tagsOfFEN(t, &tagger, other); got != s {
				t.Fatalf("%q: %q, but %q: %q", fen, s, other, got)
			}
		}
	})
}
