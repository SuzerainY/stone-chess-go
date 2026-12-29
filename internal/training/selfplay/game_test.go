package selfplay

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

func mustParse(t *testing.T, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func play(t *testing.T, p *board.Position, moves ...string) {
	t.Helper()
	for _, text := range moves {
		m, err := notation.ParseUCI(p, text)
		if err != nil {
			t.Fatal(err)
		}
		p.Make(m)
	}
}

func TestEndingOfFollowsTheRules(t *testing.T) {
	tests := []struct {
		name, fen string
		ending    Ending
		over      bool
	}{
		{"a live position", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", PlyCap, false},
		{"checkmate", "k6R/8/1K6/8/8/8/8/8 b - - 0 1", Checkmate, true},
		{"stalemate", "k7/2Q5/1K6/8/8/8/8/8 b - - 0 1", Stalemate, true},
		{"the fifty-move rule", "k7/8/1K6/8/8/8/8/7R b - - 100 90", FiftyMoves, true},
		{"one move short of the fifty-move rule", "k7/8/1K6/8/8/8/8/7R b - - 99 90", PlyCap, false},
		{"king and knight against king", "k7/8/8/8/8/8/8/K6N w - - 0 1", Material, true},
		{"two knights can still mate", "k7/8/8/8/8/8/8/K5NN w - - 0 1", PlyCap, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if ending, over := endingOf(&p); ending != tt.ending || over != tt.over {
				t.Fatalf("endingOf = %v, %v, want %v, %v", ending, over, tt.ending, tt.over)
			}
		})
	}
}

func TestOnlyTheThirdOccurrenceOfAPositionEndsTheGame(t *testing.T) {
	p := board.StartPosition()
	play(t, &p, "g1f3", "g8f6", "f3g1", "f6g8")
	if _, over := endingOf(&p); over {
		t.Fatal("the second occurrence of the start ended the game")
	}
	play(t, &p, "g1f3", "g8f6", "f3g1", "f6g8")
	if ending, over := endingOf(&p); ending != Repetition || !over {
		t.Fatalf("the third occurrence gives %v, %v, want repetition", ending, over)
	}
}

func TestTheResultFollowsTheEndingAndTheSideToMove(t *testing.T) {
	tests := []struct {
		ending Ending
		plies  int
		want   Result
	}{
		{Checkmate, 4, BlackWins},
		{Checkmate, 5, WhiteWins},
		{Stalemate, 5, Drawn},
		{Repetition, 8, Drawn},
		{FiftyMoves, 9, Drawn},
		{Material, 10, Drawn},
		{PlyCap, 11, NoResult},
	}
	for _, tt := range tests {
		g := Game{Moves: make([]chess.Move, tt.plies), Ending: tt.ending}
		if got := g.Result(); got != tt.want {
			t.Errorf("%v after %d plies = %v, want %v", tt.ending, tt.plies, got, tt.want)
		}
	}
}
