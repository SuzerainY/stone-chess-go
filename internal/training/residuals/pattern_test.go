package residuals

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func mustParse(t *testing.T, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

const rooksFEN = "r4rk1/pp3ppp/2p5/8/8/4P3/PP3PPP/2RR2K1 b - - 0 25"

var (
	whiteShows = Showing{Side: chess.White, Shown: true}
	blackShows = Showing{Side: chess.Black, Shown: true}
)

func TestJudgeNamesTheSideWithMoreOfEachPattern(t *testing.T) {
	cases := []struct {
		name string
		fen  string
		want [NumPatterns]Showing
	}{
		{
			"White's two isolated pawns", "3rk3/pp3ppp/8/8/8/8/P1P2PPP/3RK3 w - - 0 30",
			[NumPatterns]Showing{Isolated: whiteShows},
		},
		{
			"Black's backward d6", "3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25",
			[NumPatterns]Showing{Backward: blackShows, RookHalfOpen: whiteShows},
		},
		{
			"White's doubled b-pawns", "8/pp3kpp/2p5/8/8/1P6/PP3KPP/8 w - - 0 30",
			[NumPatterns]Showing{Doubled: whiteShows},
		},
		{
			"as many isolated pawns on each side", "4k3/4p3/8/8/4P3/8/8/4K3 w - - 0 1",
			[NumPatterns]Showing{},
		},
		{
			"White's rooks on the open d-file and the half-open c-file", rooksFEN,
			[NumPatterns]Showing{RookOpen: whiteShows, RookHalfOpen: whiteShows},
		},
		{
			"Black's rook on the half-open e-file", "4r1k1/pp3ppp/1np5/8/3N4/4P3/PP3PPP/5RK1 w - - 0 25",
			[NumPatterns]Showing{RookHalfOpen: blackShows},
		},
		{
			"a rook on the open d-file each", "3r2k1/pp3ppp/2n5/8/3N4/8/PP3PPP/3R2K1 w - - 0 25",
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

func TestJudgeCountsTheRookPatternsWhereEachSideHasARookFromPhase6(t *testing.T) {
	cases := []struct {
		name    string
		fen     string
		counted bool
	}{
		{"two rooks each", rooksFEN, true},
		{"a rook and a knight each, phase 6", "3r2k1/pp3ppp/2n5/8/3N4/8/PP3PPP/3R2K1 w - - 0 25", true},
		{"a rook each, phase 4", "r5k1/pp3ppp/2p5/8/8/4P3/PP3PPP/2R3K1 w - - 0 25", false},
		{"no rook for Black, phase 6", "2q3k1/pp3ppp/2p5/8/8/4P3/PP3PPP/2R3K1 w - - 0 25", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mustParse(t, c.fen)
			shows := Judge(&p)
			for pattern := range NumPatterns {
				want := c.counted || populationOf[pattern] == everyPosition
				if shows[pattern].Counted != want || shows[pattern].Shown && !want {
					t.Errorf("%v: %+v, want counted %v and shown only if counted", pattern, shows[pattern], want)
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
