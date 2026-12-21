package pawnresiduals

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func mustParse(t *testing.T, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestJudgeNamesTheSideWithMoreOfEachPattern(t *testing.T) {
	cases := []struct {
		name string
		fen  string
		want [NumPatterns]Showing
	}{
		{
			"White's two isolated pawns", "3rk3/pp3ppp/8/8/8/8/P1P2PPP/3RK3 w - - 0 30",
			[NumPatterns]Showing{Isolated: {chess.White, true}},
		},
		{
			"Black's backward d6", "3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25",
			[NumPatterns]Showing{Backward: {chess.Black, true}},
		},
		{
			"White's doubled b-pawns", "8/pp3kpp/2p5/8/8/1P6/PP3KPP/8 w - - 0 30",
			[NumPatterns]Showing{Doubled: {chess.White, true}},
		},
		{
			"as many isolated pawns on each side", "4k3/4p3/8/8/4P3/8/8/4K3 w - - 0 1",
			[NumPatterns]Showing{},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mustParse(t, c.fen)
			got := Judge(&p)
			for pattern := range NumPatterns {
				if got[pattern].Shown != c.want[pattern].Shown ||
					got[pattern].Shown && got[pattern].Side != c.want[pattern].Side {
					t.Errorf("%v: %+v, want %+v", pattern, got[pattern], c.want[pattern])
				}
			}
		})
	}
}

func TestPatternsHaveNamesThatParseBack(t *testing.T) {
	for p := range NumPatterns {
		if got, ok := ParsePattern(p.String()); !ok || got != p {
			t.Errorf("%v parses as %v, %v", p, got, ok)
		}
	}
	if _, ok := ParsePattern("passed"); ok {
		t.Error("an unknown pattern parsed")
	}
}
