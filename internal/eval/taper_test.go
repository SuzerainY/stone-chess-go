package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func phaseOf(p *board.Position) int {
	return gamePhase(tables.sum(p, chess.WhitePawn, chess.NoPiece))
}

func TestTaperBlendsMiddlegameAndEndgameByPhase(t *testing.T) {
	tests := []struct {
		name          string
		mg, eg, phase int
		want          int
	}{
		{"full phase is the middlegame score", 100, 20, maxPhase, 100},
		{"zero phase is the endgame score", 100, 20, 0, 20},
		{"half phase is the average", 100, 20, maxPhase / 2, 60},
		{"negated scores taper to the negation", -100, -20, maxPhase / 2, -60},
		{"a positive remainder rounds toward zero", 1, 0, maxPhase / 2, 0},
		{"a negative remainder rounds toward zero", -1, 0, maxPhase / 2, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := taper(tt.mg, tt.eg, tt.phase); got != tt.want {
				t.Fatalf("taper(%d, %d, %d) = %d, want %d", tt.mg, tt.eg, tt.phase, got, tt.want)
			}
		})
	}
}

func TestPhaseCountsMinorsRooksAndQueensUpToTheCap(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		want int
	}{
		{"start position", testFENs[0], maxPhase},
		{"bare kings", "8/8/8/4k3/8/8/8/4K3 w - - 0 1", 0},
		{"pawns do not count", "8/pppp4/8/4k3/8/8/PPPP4/4K3 w - - 0 1", 0},
		{"knight and bishop", "8/8/8/4k3/8/8/8/2B1K1N1 w - - 0 1", 2},
		{"rook", "8/8/8/4k3/8/8/8/R3K3 w - - 0 1", 2},
		{"queen against rook", "r7/8/8/4k3/8/8/8/3QK3 w - - 0 1", 6},
		{"six queens and a rook are capped", "1QQQQQQ1/8/8/8/8/8/7R/k6K w - - 0 1", maxPhase},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if got := phaseOf(&p); got != tt.want {
				t.Fatalf("phase = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestTempoIsTaperedAndTruncated(t *testing.T) {
	tests := []struct{ phase, want int }{{maxPhase, tempoMG}, {0, 0}, {4, 1}, {12, tempoMG / 2}}
	for _, tt := range tests {
		if got := tempo(tt.phase); got != tt.want {
			t.Fatalf("tempo(%d) = %d, want %d", tt.phase, got, tt.want)
		}
	}
}
