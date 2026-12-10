package board

import "testing"

func TestIsCaptureMeansAnEnemyOnTheTargetOrEnPassant(t *testing.T) {
	cases := []struct {
		name, fen, uci string
		want           bool
	}{
		{"a capture", "4k3/8/8/3p4/4P3/8/8/4K3 w - - 0 1", "e4d5", true},
		{"a quiet move", "4k3/8/8/3p4/4P3/8/8/4K3 w - - 0 1", "e4e5", false},
		{"en passant onto an empty square", "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1", "e5d6", true},
		{"a capturing promotion", "3rk3/4P3/8/8/8/8/8/4K3 w - - 0 1", "e7d8q", true},
		{"a quiet promotion", "4k3/1P6/8/8/8/8/8/4K3 w - - 0 1", "b7b8q", false},
		{"kingside castling onto its own rook", castlingFEN, "e1g1", false},
		{"queenside castling onto its own rook", blackCastlingFEN, "e8c8", false},
	}
	for _, c := range cases {
		p := mustParse(t, c.fen)
		if got := p.IsCapture(findMove(t, &p, c.uci)); got != c.want {
			t.Errorf("%s: IsCapture(%s) = %v, want %v", c.name, c.uci, got, c.want)
		}
	}
}
