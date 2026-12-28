package search

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

func TestHistoryHoldsAFiftyMoveRunPlusTheDeepestSearch(t *testing.T) {
	if board.FiftyMovePlies+MaxPly > board.HistoryKeys {
		t.Fatalf("%d plies of history plus MaxPly %d exceed the %d-key ring",
			board.FiftyMovePlies, MaxPly, board.HistoryKeys)
	}
}

func TestEvaluationStaysBelowMateScores(t *testing.T) {
	for _, fen := range []string{
		"QQQ5/QQQ5/QQQ5/8/7k/8/8/4K3 w - - 0 1",
		"4k3/8/8/7K/8/qqq5/qqq5/qqq5 b - - 0 1",
	} {
		p, err := board.ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		if score := eval.Evaluate(&p); score >= MateBound || score <= -MateBound {
			t.Fatalf("Evaluate(%q) = %d reaches the mate scores at %d", fen, score, MateBound)
		}
	}
}

func TestMateInCountsMovesFromTheRoot(t *testing.T) {
	tests := []struct {
		score, moves int
		mate         bool
	}{
		{Mate - 1, 1, true},
		{Mate - 3, 2, true},
		{Mate - 5, 3, true},
		{-Mate + 2, -1, true},
		{-Mate + 4, -2, true},
		{MateBound, (MaxPly + 1) / 2, true},
		{MateBound - 1, 0, false},
		{0, 0, false},
		{-MateBound + 1, 0, false},
	}
	for _, tt := range tests {
		if moves, mate := MateIn(tt.score); moves != tt.moves || mate != tt.mate {
			t.Fatalf("MateIn(%d) = %d, %v, want %d, %v", tt.score, moves, mate, tt.moves, tt.mate)
		}
	}
}
