package regression

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestBestMoveIsSolvedOnlyByAListedMoveAndAvoidMoveOnlyByAnyOther(t *testing.T) {
	p := board.StartPosition()
	listed := uciMove(t, &p, "e2e4")
	other := uciMove(t, &p, "d2d4")
	cases := []struct {
		kind   kind
		played chess.Move
		want   bool
	}{
		{bestMove, listed, true},
		{bestMove, other, false},
		{avoidMove, listed, false},
		{avoidMove, other, true},
	}
	for _, c := range cases {
		e := Entry{kind: c.kind, moves: []chess.Move{listed}, position: p}
		if got := e.solvedBy(c.played); got != c.want {
			t.Errorf("%s %v, played %v: solved %v, want %v", c.kind, listed, c.played, got, c.want)
		}
	}
}
