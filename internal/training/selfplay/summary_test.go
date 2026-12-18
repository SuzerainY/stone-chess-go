package selfplay

import (
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func gameOf(plies int, ending Ending, starts int, first chess.Move) Game {
	moves := make([]chess.Move, plies)
	moves[0] = first
	return Game{Starts: starts, Moves: moves, Ending: ending}
}

func TestTheSummaryCountsResultsEndingsStartsLengthsAndRepeats(t *testing.T) {
	var s Summary
	s.Add([]Game{
		gameOf(41, Checkmate, 1, 1),
		gameOf(40, Checkmate, 2, 2),
		gameOf(100, Repetition, 1, 3),
	})
	s.Add([]Game{gameOf(41, Checkmate, 1, 1), gameOf(60, PlyCap, 4, 5)})
	want := []string{
		"games 5\n",
		"results 1-0 2 0-1 1 1/2-1/2 1 * 1\n",
		"white score 62.5% of the games with a result\n",
		"endings checkmate 3 stalemate 0 repetition 1 fifty-moves 0 material 0 ply-cap 1\n",
		"starts rejected 44.4%, 4 of 9\n",
		"plies 50.0% 41, 90.0% 100, 99.0% 100, 99.9% 100, longest 100\n",
		"identical games 1, 20.00%\n",
	}
	if got := s.Text(); got != strings.Join(want, "") {
		t.Fatalf("summary:\n%s\nwant:\n%s", got, strings.Join(want, ""))
	}
}
