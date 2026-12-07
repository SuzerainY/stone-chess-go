package board

import "testing"

func TestInCheckIsTrueOnlyWhenTheSideToMoveIsAttacked(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		want bool
	}{
		{"start position", startFEN, false},
		{"black to move after 1.e4", "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1", false},
		{"rook along the rank", "4k3/8/8/8/8/8/8/r3K3 w - - 0 1", true},
		{"rook blocked by a pinned bishop", "4k3/8/8/8/8/8/8/r1B1K3 w - - 0 1", false},
		{"knight", "4k3/8/8/8/8/3n4/8/4K3 w - - 0 1", true},
		{"pawn diagonally", "4k3/8/8/8/8/8/3p4/4K3 w - - 0 1", true},
		{"pawn straight ahead", "4k3/8/8/8/8/8/4p3/4K3 w - - 0 1", false},
		{"bishop along the diagonal", "4k3/8/8/b7/8/8/8/4K3 w - - 0 1", true},
		{"queen along the rank", "4k3/8/8/8/8/8/8/4K2q w - - 0 1", true},
		{"double check", "k7/8/8/8/4r3/3n4/8/4K3 w - - 0 1", true},
		{"black king checked by a rook", "4k2R/8/8/8/8/8/8/4K3 b - - 0 1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if got := p.InCheck(); got != tt.want {
				t.Fatalf("InCheck() = %v, want %v", got, tt.want)
			}
		})
	}
}
