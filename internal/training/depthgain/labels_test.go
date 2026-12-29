package depthgain

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	tolerance = 1e-12
	mateScore = 31000
)

func near(a, b float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestTheWinChanceIsAHalfAtZeroAndUsesTheTrialsScale(t *testing.T) {
	cases := []struct {
		score int
		want  float64
	}{
		{0, 0.5},
		{145, 1 / (1 + math.Exp(-1))},
		{-290, 1 / (1 + math.Exp(2))},
	}
	for _, c := range cases {
		if got := WinChance(c.score); !near(got, c.want) {
			t.Errorf("WinChance(%d) = %v, want %v", c.score, got, c.want)
		}
	}
}

func TestTheGainIsTheShallowErrorMinusTheDeepErrorAgainstTheSideToMovesResult(t *testing.T) {
	cases := []struct {
		labels Labels
		want   float64
	}{
		{Labels{Shallow: 0, Deep: 145, Outcome: netdata.Win}, 0.25 - sq(1-WinChance(145))},
		{Labels{Shallow: 145, Deep: 0, Outcome: netdata.Loss}, sq(WinChance(145)) - 0.25},
		{Labels{Shallow: 145, Deep: -145, Outcome: netdata.Draw}, 0},
		{Labels{Shallow: 60, Deep: 60, Outcome: netdata.Win}, 0},
	}
	for _, c := range cases {
		if got := c.labels.gain(); !near(got, c.want) {
			t.Errorf("%+v: gain %v, want %v", c.labels, got, c.want)
		}
	}
}

func sq(x float64) float64 {
	return x * x
}

func TestTheChangeIsTheGapBetweenTheTwoWinChances(t *testing.T) {
	l := Labels{Shallow: 145, Deep: -145}
	if got, want := l.change(), WinChance(145)-WinChance(-145); !near(got, want) {
		t.Fatalf("change %v, want %v", got, want)
	}
}

func TestAPositionWithNoNextLabelHasNoSwing(t *testing.T) {
	if got := Swing(300, nil); got != 0 {
		t.Fatalf("swing %v, want 0", got)
	}
}

func TestTheSwingReadsTheNextLabelFromTheSameSide(t *testing.T) {
	after := []selfplay.Label{{Score: -100}, {Score: 900}}
	if got := Swing(100, after); !near(got, 0) {
		t.Fatalf("a reply of -100 to +100 agrees, but the swing is %v", got)
	}
	if got, want := Swing(0, after[:1]), WinChance(100)-0.5; !near(got, want) {
		t.Fatalf("swing %v, want %v", got, want)
	}
}

func TestTheSwingClipsTheNextScoreToTheScoreLimit(t *testing.T) {
	mate := []selfplay.Label{{Score: -mateScore}}
	limit := []selfplay.Label{{Score: -netdata.ScoreLimit}}
	if got, want := Swing(0, mate), Swing(0, limit); got != want {
		t.Fatalf("swing after a mate %v, want %v as at the score limit", got, want)
	}
}
