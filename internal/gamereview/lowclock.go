package gamereview

import (
	"strconv"
	"time"
)

const (
	lowClockFraction   = 10
	lowClockIncrements = 5
	lowClockSection    = "low_clock"
)

var lowClockCells = map[bool]string{false: "0", true: "1"}

type lowClockCounts struct {
	moves  int
	low    int
	checks map[string]int
}

func (tc timeControl) lowClockLine() time.Duration {
	line := tc.base / lowClockFraction
	if tc.increment == 0 {
		return line
	}
	return min(line, lowClockIncrements*tc.increment)
}

func lowClock(r *review, m *move) bool {
	return m.clockBefore < r.timeControl.lowClockLine()
}

func lowClockCell(r *review, m *move) []string {
	if m.colour != r.stone {
		return []string{""}
	}
	return []string{lowClockCells[lowClock(r, m)]}
}

func firstLowClockCell(r *review) []string {
	m, ok := firstStoneMove(r, func(m *move) bool { return lowClock(r, m) })
	if !ok {
		return []string{""}
	}
	return []string{strconv.Itoa(m.number)}
}

func lowClockSummary(s *table, reviews []review) {
	byTimeControl := map[string]*lowClockCounts{}
	for i := range reviews {
		r := &reviews[i]
		c := byTimeControl[r.timeControl.text]
		if c == nil {
			c = &lowClockCounts{checks: map[string]int{}}
			byTimeControl[r.timeControl.text] = c
		}
		c.count(r)
	}
	for _, tc := range timeControlOrder(reviews) {
		c := byTimeControl[tc.text]
		if c.moves == 0 {
			continue
		}
		s.add(lowClockSection, tc.text, "stone_moves", strconv.Itoa(c.moves))
		s.add(lowClockSection, tc.text, "low_clock_moves", strconv.Itoa(c.low))
		s.add(lowClockSection, tc.text, "low_clock_pct", fixed(percentBase*float64(c.low)/float64(c.moves), decimals))
		s.add(lowClockSection, tc.text, "low_clock_mistakes", strconv.Itoa(c.checks[checkMistake]))
		s.add(lowClockSection, tc.text, "low_clock_blunders", strconv.Itoa(c.checks[checkBlunder]))
	}
}

func (c *lowClockCounts) count(r *review) {
	losses := map[int]string{}
	for _, f := range moveLossCheck(r) {
		losses[f.ply] = f.check
	}
	for m := range r.stoneMoves() {
		c.moves++
		if lowClock(r, m) {
			c.low++
			c.checks[losses[m.number]]++
		}
	}
}
