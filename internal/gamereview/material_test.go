package gamereview

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestSignatureListsStonesPiecesFirst(t *testing.T) {
	p, err := board.ParseFEN("4k3/1r3ppp/8/8/8/8/5PP1/4K2Q w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	sides := materials(&p)
	cases := []struct {
		stone chess.Color
		want  string
	}{
		{chess.White, "KQPPvKRPPP"},
		{chess.Black, "KRPPPvKQPP"},
		{unknownColour, "KQPPvKRPPP"},
	}
	for _, c := range cases {
		if got := signature(sides, c.stone); got != c.want {
			t.Errorf("signature(stone %d) = %q, want %q", c.stone, got, c.want)
		}
	}
}

func TestPhaseBucketsSplitAt17And9(t *testing.T) {
	cases := map[int]string{24: "17-24", 17: "17-24", 16: "9-16", 9: "9-16", 8: "0-8", 0: "0-8"}
	for phase, want := range cases {
		if got := bucketNames[phaseBuckets[phase]]; got != want {
			t.Errorf("phase %d is in %q, want %q", phase, got, want)
		}
	}
}
