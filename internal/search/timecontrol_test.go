package search

import (
	"testing"
	"time"
)

const (
	overhead  = 100 * time.Millisecond
	hugeLimit = (NoTimeLimit - overhead) / 5 * 2
)

func clock(left, increment time.Duration, movesToGo int) TimeControl {
	return TimeControl{Mode: Clock, Left: left, Increment: increment, MovesToGo: movesToGo, Overhead: overhead}
}

func TestClockBudgetsFollowTheRoadmapFormula(t *testing.T) {
	const (
		ms              = time.Millisecond
		us              = time.Microsecond
		tripleOverflows = time.Duration(5_400_000_000_000_000_000)
	)
	tests := []struct {
		name       string
		tc         TimeControl
		phase      int
		soft, hard time.Duration
	}{
		{"full material expects 40 moves", clock(time.Minute, 0, 0), 24, 1497500 * us, 4492500 * us},
		{"bare kings expect 20 moves", clock(time.Minute, 0, 0), 0, 2995 * ms, 8985 * ms},
		{"half the material expects 30 moves", clock(time.Minute, 0, 0), 12, 1996666666, 5989999998},
		{"three quarters of the increment", clock(10*time.Second, time.Second, 0), 24, 997500 * us, 2992500 * us},
		{"1 s left and a 10 s increment", clock(time.Second, 10*time.Second, 0), 24, 360 * ms, 360 * ms},
		{"an empty clock still gets 1 ms", clock(0, 0, 0), 24, 25 * us, 75 * us},
		{"a negative clock still gets 1 ms", clock(-2*time.Second, 0, 0), 24, 25 * us, 75 * us},
		{"movestogo 1", clock(10*time.Second, 0, 1), 24, 3960 * ms, 3960 * ms},
		{"movestogo replaces the material", clock(time.Minute, 0, 10), 0, 5990 * ms, 17970 * ms},
		{"movestogo is capped at 50", clock(100*time.Second, 0, 80), 24, 1998 * ms, 5994 * ms},
		{"a huge increment", clock(10*time.Second, NoTimeLimit, 0), 24, 3960 * ms, 3960 * ms},
		{"an increment whose triple overflows", clock(10*time.Second, tripleOverflows, 0), 24, 3960 * ms, 3960 * ms},
		{"a huge clock and increment saturate", clock(NoTimeLimit, NoTimeLimit, 1), 24, hugeLimit, hugeLimit},
		{"no Move Overhead", TimeControl{Mode: Clock, Left: 4 * time.Second}, 24, 100 * ms, 300 * ms},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.tc.budget(tt.phase); got != (budget{soft: tt.soft, hard: tt.hard, timed: true}) {
				t.Fatalf("budget %+v, want soft %v and hard %v", got, tt.soft, tt.hard)
			}
		})
	}
}

func TestMoveTimeLessOverheadIsBothLimits(t *testing.T) {
	tests := []struct {
		moveTime, want time.Duration
	}{
		{time.Second, 900 * time.Millisecond},
		{50 * time.Millisecond, time.Millisecond},
	}
	for _, tt := range tests {
		tc := TimeControl{Mode: MoveTime, MoveTime: tt.moveTime, Overhead: overhead, Left: time.Hour}
		if got := tc.budget(0); got != (budget{soft: tt.want, hard: tt.want, timed: true}) {
			t.Fatalf("movetime %v gives %+v, want both limits %v", tt.moveTime, got, tt.want)
		}
	}
}

func TestUntimedSearchesHaveNoTimeLimit(t *testing.T) {
	tc := TimeControl{Left: time.Millisecond, MoveTime: time.Millisecond}
	if got := tc.budget(24); got != (budget{soft: NoTimeLimit, hard: NoTimeLimit}) {
		t.Fatalf("an untimed search has budget %+v, want no limit", got)
	}
}

func TestMovesLeftComeFromMovesToGoOrTheMaterial(t *testing.T) {
	tests := []struct {
		movesToGo, phase, want int
	}{
		{0, 0, 20}, {0, 12, 30}, {0, 24, 40}, {0, 23, 39}, {3, 24, 3}, {50, 0, 50}, {51, 0, 50},
	}
	for _, tt := range tests {
		if got := movesLeft(tt.movesToGo, tt.phase); got != tt.want {
			t.Fatalf("movesLeft(%d, %d) = %d, want %d", tt.movesToGo, tt.phase, got, tt.want)
		}
	}
}
