package positiontypes

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func countMovesOf(p *board.Position) moveCounts {
	var safe []chess.Move
	n := countMoves(p, &safe)
	n.safeChecks *= indicator(len(safe) == n.safeChecks)
	return n
}

func countMovesByMakingEach(p *board.Position) moveCounts {
	var list board.MoveList
	p.GenerateLegal(&list)
	q := *p
	var n moveCounts
	for _, m := range list.Moves() {
		if readsHiddenState[m.Kind()] {
			continue
		}
		n.moves++
		n.safeChecks += indicator(isSafeCheck(&q, m))
	}
	return n
}

func TestCountMovesFindsTheSafeChecksThatMakingEveryMoveFinds(t *testing.T) {
	walk(checkedWalk, func(p *board.Position) {
		if got, want := countMovesOf(p), countMovesByMakingEach(p); got != want {
			t.Fatalf("%q: %+v, making every move gives %+v", p.FEN(), got, want)
		}
	})
}

func TestCountMovesCountsTheMovesOfTheBoardWithItsHiddenStateCleared(t *testing.T) {
	walk(checkedWalk, func(p *board.Position) {
		cleared := mustParse(t, hiddenStateCleared(p.FEN()))
		var list board.MoveList
		cleared.GenerateLegal(&list)
		if got, want := countMovesOf(p).moves, len(list.Moves()); got != want {
			t.Fatalf("%q: %d moves, the cleared board has %d", p.FEN(), got, want)
		}
	})
}

func TestSafeChecksCountsCheckingPromotionsAndNotCapturableChecks(t *testing.T) {
	tests := []struct {
		fen  string
		want moveCounts
	}{
		{"7k/1P6/8/8/8/8/8/K7 w - - 0 1", moveCounts{moves: 7, safeChecks: 2}},
		{"k7/8/8/8/8/8/8/1R2K2R w - - 0 1", moveCounts{moves: 24, safeChecks: 2}},
		{"kr6/8/8/8/8/8/8/1R2K3 w - - 0 1", moveCounts{moves: 15, safeChecks: 1}},
	}
	for _, tt := range tests {
		p := mustParse(t, tt.fen)
		if got := countMovesOf(&p); got != tt.want {
			t.Errorf("%s: %+v, want %+v", tt.fen, got, tt.want)
		}
	}
}
