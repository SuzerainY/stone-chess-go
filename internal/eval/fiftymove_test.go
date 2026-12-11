package eval

import "testing"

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

func TestEvaluateScalesTheWholeScoreByTheHalfmoveClock(t *testing.T) {
	const (
		fresh = "r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R b KQkq - 0 4"
		aged  = "r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R b KQkq - 60 4"
	)
	p, q := mustParse(t, fresh), mustParse(t, aged)
	if got, want := Evaluate(&q), scaleFiftyMove(Evaluate(&p), 60); got != want {
		t.Fatalf("Evaluate at halfmove 60 = %d, want %d, the score at halfmove 0 scaled", got, want)
	}
}
