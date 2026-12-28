package search

import (
	"math"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

type TimeMode uint8

const (
	Untimed TimeMode = iota
	Clock
	Increment
	MoveTime
	numTimeModes
)

const (
	NoTimeLimit   = time.Duration(math.MaxInt64)
	earliestTime  = time.Duration(math.MinInt64)
	minimumTime   = time.Millisecond
	maxMovesToGo  = 50
	fewMovesLeft  = 30
	manyMovesLeft = 50
)

type TimeControl struct {
	Mode      TimeMode
	Left      time.Duration
	Increment time.Duration
	MovesToGo int
	MoveTime  time.Duration
	Overhead  time.Duration
	Start     time.Time
}

type budget struct {
	soft, hard time.Duration
	timed      bool
}

var budgets = [numTimeModes]func(*TimeControl, int) budget{
	Untimed:   untimedBudget,
	Clock:     clockBudget,
	Increment: incrementBudget,
	MoveTime:  moveTimeBudget,
}

func (tc *TimeControl) budget(phase int) budget {
	return budgets[tc.Mode](tc, phase)
}

func untimedBudget(*TimeControl, int) budget {
	return budget{soft: NoTimeLimit, hard: NoTimeLimit}
}

func moveTimeBudget(tc *TimeControl, _ int) budget {
	limit := afterOverhead(tc.MoveTime, tc.Overhead)
	return budget{soft: limit, hard: limit, timed: true}
}

func clockBudget(tc *TimeControl, phase int) budget {
	soft := tc.softLimit(tc.evenShare(phase))
	hard := min(min(soft, NoTimeLimit/3)*3, afterOverhead(tc.Left, tc.Overhead)/5*2)
	return budget{soft: min(soft, hard), hard: hard, timed: true}
}

func incrementBudget(tc *TimeControl, phase int) budget {
	b, share := clockBudget(tc, phase), tc.evenShare(phase)
	b.soft = min(tc.softLimit(saturatingAdd(share, share/2)), b.hard)
	return b
}

func (tc *TimeControl) evenShare(phase int) time.Duration {
	return afterOverhead(tc.Left, tc.Overhead) / time.Duration(movesLeft(tc.MovesToGo, phase))
}

func (tc *TimeControl) softLimit(share time.Duration) time.Duration {
	return max(saturatingAdd(share-tc.Overhead, tc.Increment-tc.Increment/4), minimumTime)
}

func afterOverhead(t, overhead time.Duration) time.Duration {
	return max(saturatingSub(t, overhead), minimumTime)
}

func movesLeft(movesToGo, phase int) int {
	if movesToGo > 0 {
		return min(movesToGo, maxMovesToGo)
	}
	return fewMovesLeft + (manyMovesLeft-fewMovesLeft)*phase/eval.MaxPhase
}

func saturatingAdd(a, b time.Duration) time.Duration {
	return min(a, NoTimeLimit-b) + b
}

func saturatingSub(a, b time.Duration) time.Duration {
	return max(a, earliestTime+b) - b
}
