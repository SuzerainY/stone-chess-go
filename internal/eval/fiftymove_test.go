package eval

import (
	"fmt"
	"testing"
)

func TestFiftyMoveScaleShrinksTheScoreWithTheHalfmoveClock(t *testing.T) {
	tests := []struct {
		name     string
		score    int
		halfmove int
		want     int
	}{
		{"a fresh clock keeps the score", 200, 0, 200},
		{"halfway to the limit", 200, 50, 150},
		{"halfway to the limit, favouring Black", -200, 50, -150},
		{"the limit halves the score", 200, 100, 100},
		{"a positive score truncates toward zero", 7, 1, 6},
		{"a negative score truncates toward zero", -7, 1, -6},
		{"a clock past the limit scales as the limit", 200, 150, 100},
		{"a saturated clock scales as the limit", -200, 65535, -100},
		{"a draw stays a draw", 0, 99, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := scaleFiftyMove(tt.score, tt.halfmove); got != tt.want {
				t.Fatalf("scaleFiftyMove(%d, %d) = %d, want %d", tt.score, tt.halfmove, got, tt.want)
			}
		})
	}
}

func TestEvaluateIsTheClockZeroScoreScaledByTheHalfmoveClock(t *testing.T) {
	positions := []string{
		"8/8/8/3k4/8/8/8/R3K3 w - - %d 1",
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - %d 1",
		"r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - %d 4",
	}
	for _, format := range positions {
		fresh := mustParse(t, fmt.Sprintf(format, 0))
		base := Evaluate(&fresh)
		for _, halfmove := range []int{0, 1, 50, 99, 100, 150} {
			p := mustParse(t, fmt.Sprintf(format, halfmove))
			want := base * (200 - min(halfmove, 100)) / 200
			if got := Evaluate(&p); got != want {
				t.Errorf("Evaluate(%q) = %d, want %d from %d at clock 0", p.FEN(), got, want, base)
			}
		}
	}
}
