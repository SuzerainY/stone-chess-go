package eval

import "testing"

func TestBishopPairNeedsBishopsOnBothColours(t *testing.T) {
	tests := []struct {
		name   string
		fen    string
		mg, eg int
	}{
		{"White's pair", "4k3/8/8/8/8/8/8/2B1KB2 w - - 0 1", weights[bishopPairMG], weights[bishopPairEG]},
		{"Black's pair", "2b1kb2/8/8/8/8/8/8/4K3 w - - 0 1", -weights[bishopPairMG], -weights[bishopPairEG]},
		{"both pairs cancel", "2b1kb2/8/8/8/8/8/8/2B1KB2 w - - 0 1", 0, 0},
		{"two bishops on one colour", "4k3/8/8/8/8/4B3/8/2B1K3 w - - 0 1", 0, 0},
		{"one bishop each", "2b1k3/8/8/8/8/8/8/2B1K3 w - - 0 1", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if mg, eg := bishopPairs(&p); mg != tt.mg || eg != tt.eg {
				t.Fatalf("bishopPairs = %d, %d, want %d, %d", mg, eg, tt.mg, tt.eg)
			}
		})
	}
}
