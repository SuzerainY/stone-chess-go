package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestTheDrawishMarginIsTheLargerMinorWhicheverItIs(t *testing.T) {
	for _, tt := range []struct{ knight, bishop, want int }{{375, 391, 391}, {400, 391, 400}, {350, 350, 350}} {
		material := [chess.NumPieceTypes]int{chess.Knight: tt.knight, chess.Bishop: tt.bishop}
		if got := largerMinor(&material); got != tt.want {
			t.Errorf("knight %d, bishop %d: margin %d, want %d", tt.knight, tt.bishop, got, tt.want)
		}
	}
	if drawishMargin != largerMinor(&endgameMaterial) {
		t.Errorf("the margin is %d, not the larger minor of the current weights", drawishMargin)
	}
}

func TestDrawishScaleQuartersOnlyAPawnlessSmallLead(t *testing.T) {
	tests := []struct {
		name  string
		fen   string
		white int
		want  int
	}{
		{"rook against bishop", "4k3/8/8/2b5/8/8/8/R3K3 w - - 0 1", 200, 50},
		{"rook against knight", "4k3/8/8/2n5/8/8/8/R3K3 w - - 0 1", 200, 50},
		{"rook against bishop, favouring Black", "4k3/8/8/2b5/8/8/8/R3K3 w - - 0 1", -200, -50},
		{"a negative score truncates toward zero", "4k3/8/8/2b5/8/8/8/R3K3 w - - 0 1", -7, -1},
		{"rook and pawn against bishop", "4k3/8/8/2b5/8/8/4P3/R3K3 w - - 0 1", 200, 200},
		{"rook and bishop against rook", "4k3/8/8/8/2r5/8/8/R1B1K3 w - - 0 1", 200, 50},
		{"rook and knight against rook", "4k3/8/8/8/2r5/8/8/R3KN2 w - - 0 1", 200, 50},
		{"queen against rook", "4k3/8/8/2r5/8/8/8/Q3K3 w - - 0 1", 200, 200},
		{"a lead for the side with the rook's opponent", "4k3/8/8/2b5/8/8/8/R3K3 w - - 0 1", -10, -2},
		{"bishop against pawns", "4k3/pp6/8/8/8/8/8/2B1K3 w - - 0 1", 400, 100},
		{"rook against pawns", "4k3/pp6/8/8/8/8/8/R3K3 w - - 0 1", 400, 400},
		{"a pawn for the stronger side", "4k3/8/8/8/8/8/P7/4K3 w - - 0 1", 100, 100},
		{"bare kings", "4k3/8/8/8/8/8/8/4K3 w - - 0 1", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if got := scaleDrawish(&p, tt.white); got != tt.want {
				t.Fatalf("scaleDrawish(%d) = %d, want %d", tt.white, got, tt.want)
			}
		})
	}
}
