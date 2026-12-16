package search

import (
	"math"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

type TimeMode uint8

const (
	Untimed TimeMode = iota
	Increment
	SuddenDeath
	MovesToGo
	MoveTime
	numTimeModes
)

const (
	NoTimeLimit   = time.Duration(math.MaxInt64)
	minimumTime   = time.Millisecond
	maxMovesToGo  = 50
	fewMovesLeft  = 30
	manyMovesLeft = 50
	floorReserve  = 15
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
	Untimed:     untimedBudget,
	Increment:   incrementBudget,
	SuddenDeath: suddenDeathBudget,
	MovesToGo:   movesToGoBudget,
	MoveTime:    moveTimeBudget,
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

func incrementBudget(tc *TimeControl, phase int) budget {
	moves := movesLeft(phase)
	evenShare := tc.left() / moves
	b := tc.evenBudget(moves)
	b.soft = min(tc.softLimit(evenShare+evenShare/2), b.hard)
	return b
}

func suddenDeathBudget(tc *TimeControl, phase int) budget {
	moves := movesLeft(phase)
	floor := (tc.left() - floorReserve*tc.Overhead) / (2 * moves)
	b := tc.evenBudget(moves)
	return budget{soft: max(b.soft, floor), hard: max(b.hard, floor), timed: true}
}

func movesToGoBudget(tc *TimeControl, _ int) budget {
	return tc.evenBudget(time.Duration(min(tc.MovesToGo, maxMovesToGo)))
}

func (tc *TimeControl) evenBudget(moves time.Duration) budget {
	left := tc.left()
	soft := tc.softLimit(left / moves)
	hard := min(min(soft, NoTimeLimit/3)*3, left/5*2)
	return budget{soft: min(soft, hard), hard: hard, timed: true}
}

func (tc *TimeControl) softLimit(share time.Duration) time.Duration {
	return max(saturatingAdd(share-tc.Overhead, tc.Increment-tc.Increment/4), minimumTime)
}

func (tc *TimeControl) left() time.Duration {
	return afterOverhead(tc.Left, tc.Overhead)
}

func afterOverhead(t, overhead time.Duration) time.Duration {
	return max(t-overhead, minimumTime)
}

func movesLeft(phase int) time.Duration {
	return time.Duration(fewMovesLeft + (manyMovesLeft-fewMovesLeft)*phase/eval.MaxPhase)
}

func saturatingAdd(a, b time.Duration) time.Duration {
	return min(a, NoTimeLimit-b) + b
}
