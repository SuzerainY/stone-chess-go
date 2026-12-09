package gamereview

import (
	"slices"
	"strconv"
	"time"
)

func clockSummary(s *table, reviews []review) {
	for _, tc := range timeControlOrder(reviews) {
		for _, n := range clockMoves {
			clockRows(s, tc.text+" move"+strconv.Itoa(n), clocksAtMove(reviews, tc.text, n))
		}
	}
}

func clocksAtMove(reviews []review, tc string, fullmove int) []time.Duration {
	var clocks []time.Duration
	for i := range reviews {
		r := &reviews[i]
		if r.timeControl.text != tc {
			continue
		}
		for m := range r.stoneMoves() {
			if m.fullmove == fullmove {
				clocks = append(clocks, m.clockAfter)
			}
		}
	}
	return clocks
}

func clockRows(s *table, group string, clocks []time.Duration) {
	if len(clocks) == 0 {
		return
	}
	var total time.Duration
	for _, c := range clocks {
		total += c
	}
	s.add("clock", group, "games", strconv.Itoa(len(clocks)))
	s.add("clock", group, "mean_ms", millis(total/time.Duration(len(clocks))))
	s.add("clock", group, "min_ms", millis(slices.Min(clocks)))
}
