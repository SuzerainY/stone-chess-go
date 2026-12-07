package search

import (
	"math/rand/v2"
	"testing"
	"time"
)

const (
	overhead        = 100 * time.Millisecond
	lichessOverhead = 300 * time.Millisecond
	typicalLag      = 150 * time.Millisecond
	slowLag         = 400 * time.Millisecond
	lagGames        = 200
	phaseFallMoves  = 60
	hugeLimit       = (NoTimeLimit - overhead) / 5 * 2
)

func clock(left, increment time.Duration, movesToGo int) TimeControl {
	return TimeControl{Mode: Clock, Left: left, Increment: increment, MovesToGo: movesToGo, Overhead: overhead}
}

func lichessClock(left, increment time.Duration) TimeControl {
	return TimeControl{Mode: Clock, Left: left, Increment: increment, Overhead: lichessOverhead}
}

func endgameBoundPhase(move int) int {
	return 24 - 18*min(move, phaseFallMoves)/phaseFallMoves
}

func measuredLichessLag(seed uint64) func() time.Duration {
	source := rand.NewPCG(seed, seed)
	lags := [...]time.Duration{slowLag, typicalLag, typicalLag, typicalLag}
	return func() time.Duration {
		return lags[source.Uint64()%uint64(len(lags))]
	}
}

func clockAfterSpendingHardLimits(
	start, increment time.Duration, moves int, lag func() time.Duration,
) (time.Duration, int) {
	left, lowest := start, start
	for move := range moves {
		tc := lichessClock(left, increment)
		spent := tc.budget(endgameBoundPhase(move)).hard + lag()
		if left -= spent; left <= 0 {
			return left, move
		}
		left += increment
		lowest = min(lowest, left)
	}
	return lowest, moves
}

func worstOfSeededGames(start, increment time.Duration, moves int) (time.Duration, int) {
	lowest, played := start, moves
	for seed := range uint64(lagGames) {
		left, n := clockAfterSpendingHardLimits(start, increment, moves, measuredLichessLag(seed))
		lowest, played = min(lowest, left), min(played, n)
	}
	return lowest, played
}

func TestZeroIncrementClockLastsALongEndgameAtTheHardLimitEveryMove(t *testing.T) {
	const wantMoves = 90
	if _, played := worstOfSeededGames(3*time.Minute, 0, wantMoves); played < wantMoves {
		t.Fatalf("3+0 at the hard limit and measured lag with %v Move Overhead flags after %d moves, want %d",
			lichessOverhead, played, wantMoves)
	}
}

func TestIncrementClockNeverFlagsAtTheHardLimitEveryMove(t *testing.T) {
	const moves = 200
	if lowest, played := worstOfSeededGames(3*time.Minute, 2*time.Second, moves); played < moves {
		t.Fatalf("3+2 at the hard limit and measured lag with %v Move Overhead flags after %d moves",
			lichessOverhead, played)
	} else if lowest < time.Second {
		t.Fatalf("3+2 falls to %v, want a floor of seconds", lowest)
	}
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
		{"full material expects 50 moves", clock(time.Minute, 0, 0), 24, 1098 * ms, 3294 * ms},
		{"bare kings expect 30 moves", clock(time.Minute, 0, 0), 0, 1896666666, 5689999998},
		{"half the material expects 40 moves", clock(time.Minute, 0, 0), 12, 1397500 * us, 4192500 * us},
		{"three quarters of the increment", clock(10*time.Second, time.Second, 0), 24, 848 * ms, 2544 * ms},
		{"1 s left and a 10 s increment", clock(time.Second, 10*time.Second, 0), 24, 360 * ms, 360 * ms},
		{"an empty clock still gets 1 ms", clock(0, 0, 0), 24, 400 * us, 400 * us},
		{"a negative clock still gets 1 ms", clock(-2*time.Second, 0, 0), 24, 400 * us, 400 * us},
		{"movestogo 1", clock(10*time.Second, 0, 1), 24, 3960 * ms, 3960 * ms},
		{"movestogo replaces the material", clock(time.Minute, 0, 10), 0, 5890 * ms, 17670 * ms},
		{"movestogo is capped at 50", clock(100*time.Second, 0, 80), 24, 1898 * ms, 5694 * ms},
		{"a huge increment", clock(10*time.Second, NoTimeLimit, 0), 24, 3960 * ms, 3960 * ms},
		{"an increment whose triple overflows", clock(10*time.Second, tripleOverflows, 0), 24, 3960 * ms, 3960 * ms},
		{"a huge clock and increment saturate", clock(NoTimeLimit, NoTimeLimit, 1), 24, hugeLimit, hugeLimit},
		{"no Move Overhead", TimeControl{Mode: Clock, Left: 4 * time.Second}, 24, 80 * ms, 240 * ms},
		{"1 s left at 3+0 on Lichess", lichessClock(time.Second, 0), 6, ms, 3 * ms},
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
		{0, 0, 30}, {0, 12, 40}, {0, 24, 50}, {0, 23, 49}, {3, 24, 3}, {50, 0, 50}, {51, 0, 50},
	}
	for _, tt := range tests {
		if got := movesLeft(tt.movesToGo, tt.phase); got != tt.want {
			t.Fatalf("movesLeft(%d, %d) = %d, want %d", tt.movesToGo, tt.phase, got, tt.want)
		}
	}
}
