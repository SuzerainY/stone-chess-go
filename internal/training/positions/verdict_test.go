package positions

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

const (
	quietScore = 20
	startFEN   = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
)

func positionOf(t *testing.T, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEachRuleGivesItsVerdict(t *testing.T) {
	tests := []struct {
		name  string
		fen   string
		move  string
		score int
		want  Verdict
	}{
		{"a quiet move in a quiet position", startFEN, "e2e4", quietScore, Passed},
		{"in check, even when the move captures", "4k3/8/8/8/8/8/4r3/4K2R w K - 0 1", "e1e2", quietScore, InCheck},
		{"a capture", "4k3/8/8/3p4/4P3/8/8/4K2R w K - 0 1", "e4d5", quietScore, Noisy},
		{"an en passant capture", "4k3/8/8/3pP3/8/8/8/4K2R w K d6 0 1", "e5d6", quietScore, Noisy},
		{"a quiet promotion", "4k3/P7/8/8/8/8/8/4K2R w K - 0 1", "a7a8q", quietScore, Noisy},
		{"the last clock below the limit", "4k3/p7/8/8/8/8/P7/4K2R w K - 69 80", "a2a3", quietScore, Passed},
		{"a clock at the limit", "4k3/p7/8/8/8/8/P7/4K2R w K - 70 80", "a2a3", quietScore, StaleClock},
		{"the largest score short of mate", startFEN, "e2e4", search.MateBound - 1, Passed},
		{"a winning mate score", startFEN, "e2e4", search.MateBound, MateScore},
		{"a losing mate score", startFEN, "e2e4", -search.MateBound, MateScore},
		{"the mop-up for the side not to move", "4k3/8/8/8/8/8/8/R3K3 b Q - 0 1", "e8d7", quietScore, MopUp},
		{"the mop-up for the side to move", "4k3/8/8/8/8/8/8/R3K3 w Q - 0 1", "e1d2", quietScore, MopUp},
		{"a king and pawn against a bare king", "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1", "e1d2", quietScore, Passed},
		{"king, bishop and pawn against a bare king", "4k3/8/8/8/8/8/4P3/2B1K3 b - - 0 1", "e8d7", quietScore, Passed},
		{"two knights against a bare king", "4k3/8/8/8/8/8/8/1N2KN2 w - - 0 1", "e1d2", quietScore, Passed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := positionOf(t, tt.fen)
			m, err := notation.ParseUCI(&p, tt.move)
			if err != nil {
				t.Fatal(err)
			}
			if got := verdictOf(&played{position: &p, move: m, score: tt.score}); got != tt.want {
				t.Errorf("verdict = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEveryVerdictHasItsOwnName(t *testing.T) {
	names := map[string]bool{}
	for v := range NumVerdicts {
		names[v.String()] = true
	}
	if len(names) != int(NumVerdicts) {
		t.Errorf("%d names for %d verdicts", len(names), NumVerdicts)
	}
}
