package search

import (
	"math"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

type TimeMode uint8

const (
	Untimed TimeMode = iota
	Clock
	MoveTime
	numTimeModes
)

const (
	NoTimeLimit   = time.Duration(math.MaxInt64)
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
	Untimed:  untimedBudget,
	Clock:    clockBudget,
	MoveTime: moveTimeBudget,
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
	left := afterOverhead(tc.Left, tc.Overhead)
	share := left/time.Duration(movesLeft(tc.MovesToGo, phase)) - tc.Overhead
	soft := max(saturatingAdd(share, tc.Increment-tc.Increment/4), minimumTime)
	hard := min(min(soft, NoTimeLimit/3)*3, left/5*2)
	return budget{soft: min(soft, hard), hard: hard, timed: true}
}

func afterOverhead(t, overhead time.Duration) time.Duration {
	return max(t-overhead, minimumTime)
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
