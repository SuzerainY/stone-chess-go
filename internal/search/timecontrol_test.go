package search

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/eval"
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
	tc := TimeControl{Mode: SuddenDeath, Left: left, Increment: increment, MovesToGo: movesToGo, Overhead: overhead}
	if movesToGo > 0 {
		tc.Mode = MovesToGo
	} else if increment > 0 {
		tc.Mode = Increment
	}
	return tc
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

func (g *timedGame) play(seed uint64, moves int, spend func(budget) time.Duration) (time.Duration, int) {
	left, lowest, lag := g.start, g.start, g.lag(seed)
	for move := range moves {
		tc := clock(left, g.increment, 0)
		tc.Overhead = g.overhead
		if left -= spend(tc.budget(endgameBoundPhase(move))) + lag(); left <= 0 {
			return left, move
		}
		left += g.increment
		lowest = min(lowest, left)
	}
	return lowest, moves
}

func (g *timedGame) worst(moves int, spend func(budget) time.Duration) (time.Duration, int) {
	lowest, played := g.start, moves
	for seed := range uint64(lagGames) {
		left, n := g.play(seed, moves, spend)
		lowest, played = min(lowest, left), min(played, n)
	}
	return lowest, played
}

func hardLimit(b budget) time.Duration {
	return b.hard
}

func mostOfSoftLimit(b budget) time.Duration {
	return b.soft / 10 * 9
}

func TestZeroIncrementClockLastsALongEndgameOnLichess(t *testing.T) {
	blitz := timedGame{"3+0", 3 * time.Minute, 0, lichessOverhead, measuredLichessLag}
	tests := []struct {
		name  string
		spend func(budget) time.Duration
		moves int
	}{
		{"the hard limit every move", hardLimit, 90},
		{"nine tenths of the soft limit every move", mostOfSoftLimit, 150},
	}
	for _, tt := range tests {
		if _, played := blitz.worst(tt.moves, tt.spend); played < tt.moves {
			t.Errorf("3+0 at %s flags after %d moves, want %d", tt.name, played, tt.moves)
		}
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
		if lowest, played := games[i].worst(moves, hardLimit); played < moves || lowest < time.Second {
			t.Errorf("%s at the hard limit every move falls to %v after %d moves, want at least 1 s for %d moves",
				games[i].name, lowest, played, moves)
		}
	}
}

func TestAnIncrementRaisesOnlyTheSoftLimit(t *testing.T) {
	for left := time.Second; left <= 10*time.Minute; left += 777 * time.Millisecond {
		for _, increment := range []time.Duration{time.Millisecond, 80 * time.Millisecond, 2 * time.Second} {
			for phase := range eval.MaxPhase + 1 {
				tc := lichessClock(left, increment)
				even := tc.evenBudget(movesLeft(phase))
				if got := tc.budget(phase); got.hard != even.hard || got.soft < even.soft || got.soft > got.hard {
					t.Fatalf("%v + %v at phase %d: budget %+v, want only the soft limit of %+v raised",
						left, increment, phase, got, even)
				}
			}
		}
	}
}

func TestMovesToGoIgnoresTheIncrementRuleAndTheFloor(t *testing.T) {
	for left := time.Second; left <= time.Minute; left += 777 * time.Millisecond {
		for _, increment := range []time.Duration{0, 2 * time.Second} {
			tc := clock(left, increment, 40)
			if got, even := tc.budget(0), tc.evenBudget(40); got != even {
				t.Fatalf("%v + %v for 40 moves: budget %+v, want an even share %+v", left, increment, got, even)
			}
		}
	}
}

func TestClockBudgetsFollowTheRoadmapFormulas(t *testing.T) {
	const (
		ms              = time.Millisecond
		us              = time.Microsecond
		tripleOverflows = time.Duration(5_400_000_000_000_000_000)
		floor           = 5200 * ms / 60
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
		{"1 s left and a 10 s increment", clock(time.Second, 10*time.Second, 0), 24, 360 * ms, 360 * ms},
		{"an empty clock still gets 1 ms", clock(0, 0, 0), 24, 400 * us, 400 * us},
		{"a negative clock still gets 1 ms", clock(-2*time.Second, 0, 0), 24, 400 * us, 400 * us},
		{"movestogo 1", clock(10*time.Second, 0, 1), 24, 3960 * ms, 3960 * ms},
		{"movestogo replaces the material", clock(time.Minute, 0, 10), 0, 5890 * ms, 17670 * ms},
		{"movestogo is capped at 50", clock(100*time.Second, 0, 80), 24, 1898 * ms, 5694 * ms},
		{"a huge increment", clock(10*time.Second, NoTimeLimit, 0), 24, 3960 * ms, 3960 * ms},
		{"an increment whose triple overflows", clock(10*time.Second, tripleOverflows, 0), 24, 3960 * ms, 3960 * ms},
		{"a huge clock and increment saturate", clock(NoTimeLimit, NoTimeLimit, 1), 24, hugeLimit, hugeLimit},
		{"no Move Overhead", TimeControl{Mode: SuddenDeath, Left: 4 * time.Second}, 24, 80 * ms, 240 * ms},
		{"1 s left at 3+0 on Lichess, below the reserve", lichessClock(time.Second, 0), 6, ms, 3 * ms},
		{"10 s left at 3+0 on Lichess, both limits on the floor", lichessClock(10*time.Second, 0), 0, floor, floor},
		{"12.9 s left at 3+0 on Lichess, soft limit on the floor", lichessClock(12900*ms, 0), 0, 135 * ms, 360 * ms},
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

func TestMovesLeftComeFromTheMaterial(t *testing.T) {
	tests := []struct {
		phase int
		want  time.Duration
	}{
		{0, 30}, {12, 40}, {23, 49}, {24, 50},
	}
	for _, tt := range tests {
		if got := movesLeft(tt.phase); got != tt.want {
			t.Fatalf("movesLeft(%d) = %d, want %d", tt.phase, got, tt.want)
		}
	}
}
