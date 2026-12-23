package netdata

import "testing"

func TestTheDeadRookPawnRuleHoldsEachClauseAtItsEdge(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		want bool
	}{
		{"a rook pawn and the king in the corner", "k7/8/8/P7/8/8/8/4K3 w - - 0 1", true},
		{"the king on the square beside the corner", "1k6/8/8/P7/8/8/8/4K3 b - - 0 1", true},
		{"the king diagonally next to the corner", "8/1k6/8/P7/8/8/8/4K3 w - - 0 1", true},
		{"the king a file too far", "2k5/8/8/P7/8/8/8/4K3 w - - 0 1", false},
		{"the king a rank too far", "8/8/k7/P7/8/8/8/4K3 w - - 0 1", false},
		{"two pawns on the rook file", "k7/8/8/P7/P7/8/8/4K3 w - - 0 1", true},
		{"a second pawn on the next file", "k7/8/8/P7/1P6/8/8/4K3 w - - 0 1", false},
		{"pawns on both rook files", "k7/8/8/P7/7P/8/8/4K3 w - - 0 1", false},
		{"a bishop that cannot reach the corner", "k7/8/8/P7/8/2B5/8/4K3 w - - 0 1", true},
		{"two such bishops", "k7/8/8/P7/8/2B5/3B4/4K3 w - - 0 1", true},
		{"a bishop that can reach the corner", "k7/8/8/P7/8/3B4/8/4K3 w - - 0 1", false},
		{"a knight beside the pawn", "k7/8/8/P7/8/8/8/1N2K3 w - - 0 1", false},
		{"a defender's pawn behind the rook pawn", "k7/8/8/P7/1p6/8/8/4K3 w - - 0 1", true},
		{"a defender's pawn level with it", "k7/8/8/Pp6/8/8/8/4K3 w - - 0 1", true},
		{"a defender's pawn it could capture", "k7/8/1p6/P7/8/8/8/4K3 w - - 0 1", false},
		{"a defender's pawn it could capture later", "k7/1p6/8/8/P7/8/8/4K3 w - - 0 1", false},
		{"a defender's pawn far away", "k7/8/8/P7/8/8/7p/4K3 w - - 0 1", true},
		{"a defender's bishop", "k7/8/8/P7/8/8/8/2b1K3 w - - 0 1", false},
		{"the other rook file", "7k/8/8/7P/8/8/8/4K3 w - - 0 1", true},
		{"the h-pawn with a bishop that cannot reach h8", "7k/8/8/7P/8/3B4/8/4K3 w - - 0 1", true},
		{"the h-pawn with a bishop that can", "7k/8/8/7P/8/8/3B4/4K3 w - - 0 1", false},
		{"black's rook pawn and white's king in the corner", "4k3/8/8/8/p7/8/8/K7 b - - 0 1", true},
		{"black's rook pawn and a white pawn it could capture", "4k3/8/8/8/p7/1P6/8/K7 b - - 0 1", false},
		{"no pawns, only a bishop", "k7/8/8/8/8/2B5/8/4K3 w - - 0 1", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := positionOf(t, tt.fen)
			if got := deadRookPawnDraw(&p); got != tt.want {
				t.Errorf("dead rook-pawn draw = %v, want %v", got, tt.want)
			}
		})
	}
}
