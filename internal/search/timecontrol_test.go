package search

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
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
	tc := TimeControl{Mode: Clock, Left: left, Increment: increment, MovesToGo: movesToGo, Overhead: overhead}
	if increment > 0 && movesToGo == 0 {
		tc.Mode = Increment
	}
	return tc
}

func hugeOneMove() TimeControl {
	return TimeControl{Mode: Increment, Left: NoTimeLimit, Increment: time.Second, MovesToGo: 1, Overhead: overhead}
}

func lichessClock(left, increment time.Duration) TimeControl {
	tc := clock(left, increment, 0)
	tc.Overhead = lichessOverhead
	return tc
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

func noLag(uint64) func() time.Duration {
	return func() time.Duration { return 0 }
}

type timedGame struct {
	name             string
	start, increment time.Duration
	overhead         time.Duration
	lag              func(seed uint64) func() time.Duration
}

func (g *timedGame) spendHardLimits(seed uint64, moves int) (time.Duration, int) {
	left, lowest, lag := g.start, g.start, g.lag(seed)
	for move := range moves {
		tc := clock(left, g.increment, 0)
		tc.Overhead = g.overhead
		if left -= tc.budget(endgameBoundPhase(move)).hard + lag(); left <= 0 {
			return left, move
		}
		left += g.increment
		lowest = min(lowest, left)
	}
	return lowest, moves
}

func (g *timedGame) worstOfSeededGames(moves int) (time.Duration, int) {
	lowest, played := g.start, moves
	for seed := range uint64(lagGames) {
		left, n := g.spendHardLimits(seed, moves)
		lowest, played = min(lowest, left), min(played, n)
	}
	return lowest, played
}

func TestZeroIncrementClockLastsALongEndgameAtTheHardLimitEveryMove(t *testing.T) {
	const wantMoves = 90
	blitz := timedGame{"3+0", 3 * time.Minute, 0, lichessOverhead, measuredLichessLag}
	if _, played := blitz.worstOfSeededGames(wantMoves); played < wantMoves {
		t.Fatalf("3+0 at the hard limit and measured lag with %v Move Overhead flags after %d moves, want %d",
			lichessOverhead, played, wantMoves)
	}
}

func TestIncrementClocksNeverFlagAtTheHardLimitEveryMove(t *testing.T) {
	const moves = 200
	games := []timedGame{
		{"8+0.08", 8 * time.Second, 80 * time.Millisecond, overhead, noLag},
		{"40+0.4", 40 * time.Second, 400 * time.Millisecond, overhead, noLag},
		{"75+0.6", 75 * time.Second, 600 * time.Millisecond, overhead, noLag},
		{"3+2", 3 * time.Minute, 2 * time.Second, lichessOverhead, measuredLichessLag},
		{"5+3", 5 * time.Minute, 3 * time.Second, lichessOverhead, measuredLichessLag},
		{"10+5", 10 * time.Minute, 5 * time.Second, lichessOverhead, measuredLichessLag},
	}
	for i := range games {
		lowest, played := games[i].worstOfSeededGames(moves)
		if played < moves {
			t.Errorf("%s at the hard limit every move flags after %d moves, want %d", games[i].name, played, moves)
		} else if lowest < time.Second {
			t.Errorf("%s at the hard limit every move falls to %v after an increment, want at least 1 s",
				games[i].name, lowest)
		}
	}
}

func TestAnIncrementRaisesOnlyTheSoftLimit(t *testing.T) {
	for left := time.Second; left <= 10*time.Minute; left += 777 * time.Millisecond {
		for _, increment := range []time.Duration{time.Millisecond, 80 * time.Millisecond, 2 * time.Second} {
			for phase := range eval.MaxPhase + 1 {
				tc := lichessClock(left, increment)
				even := clockBudget(&tc, phase)
				if got := tc.budget(phase); got.hard != even.hard || got.soft < even.soft || got.soft > got.hard {
					t.Fatalf("%v + %v at phase %d: budget %+v, want only the soft limit of %+v raised",
						left, increment, phase, got, even)
				}
			}
		}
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
		{"1.5 shares and 3/4 of the increment", clock(10*time.Second, time.Second, 0), 24, 947 * ms, 2544 * ms},
		{"movestogo keeps an even share", clock(10*time.Second, time.Second, 50), 24, 848 * ms, 2544 * ms},
		{"1 s left and a 10 s increment", clock(time.Second, 10*time.Second, 0), 24, 360 * ms, 360 * ms},
		{"an empty clock still gets 1 ms", clock(0, 0, 0), 24, 400 * us, 400 * us},
		{"a negative clock still gets 1 ms", clock(-2*time.Second, 0, 0), 24, 400 * us, 400 * us},
		{"the most negative clock still gets 1 ms", clock(math.MinInt64, 0, 0), 24, 400 * us, 400 * us},
		{"an increment does not lift a negative clock", clock(-50*ms, 2*time.Second, 0), 24, 400 * us, 400 * us},
		{"a huge clock for one move with an increment", hugeOneMove(), 24, hugeLimit, hugeLimit},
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

var (
	extremeClocks     = []time.Duration{math.MinInt64, -50 * time.Millisecond, 0, time.Minute, NoTimeLimit}
	extremeIncrements = []time.Duration{0, 2 * time.Second, NoTimeLimit}
	extremeMovesToGo  = []int{0, 1, maxMovesToGo, math.MaxInt32}
	extremeOverheads  = []time.Duration{0, overhead, 5 * time.Second}
	timedModes        = []TimeMode{Clock, Increment}
)

func requireBoundedBudget(t *testing.T, tc *TimeControl, b budget) {
	t.Helper()
	twoFifths := max(0.4*(float64(tc.Left)-float64(tc.Overhead)), float64(minimumTime)*2/5)
	if b.soft <= 0 || b.soft > b.hard || float64(b.hard) > twoFifths+1 {
		t.Fatalf("%+v: soft %v, hard %v; want 0 < soft <= hard <= %.0f ns", *tc, b.soft, b.hard, twoFifths)
	}
}

func TestClockBudgetsArePositiveAndWithinTwoFifthsOfTheClockAtEveryExtreme(t *testing.T) {
	for _, mode := range timedModes {
		for _, left := range extremeClocks {
			for _, increment := range extremeIncrements {
				for _, movesToGo := range extremeMovesToGo {
					for _, o := range extremeOverheads {
						tc := TimeControl{
							Mode: mode, Left: left, Increment: increment, MovesToGo: movesToGo, Overhead: o,
						}
						requireBoundedBudget(t, &tc, tc.budget(eval.MaxPhase))
						requireBoundedBudget(t, &tc, tc.budget(0))
					}
				}
			}
		}
	}
}

func TestMoveTimeBudgetsArePositiveAtEveryExtreme(t *testing.T) {
	for _, moveTime := range []time.Duration{0, time.Millisecond, NoTimeLimit} {
		for _, o := range extremeOverheads {
			tc := TimeControl{Mode: MoveTime, MoveTime: moveTime, Overhead: o, Left: math.MinInt64}
			if b := tc.budget(0); b.soft != b.hard || b.hard < minimumTime || b.hard > max(moveTime, minimumTime) {
				t.Fatalf("movetime %v, overhead %v: budget %+v", moveTime, o, b)
			}
		}
	}
}
