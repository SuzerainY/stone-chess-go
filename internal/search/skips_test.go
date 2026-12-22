package search

import (
	"testing"
	"time"
)

func TestMovesAreSkippedOnlyAtAShallowZeroWindowNodeOutOfCheck(t *testing.T) {
	const ply, alpha = 2, 10
	cases := []struct {
		name        string
		depth, beta int
		inCheck     bool
		trend       improvement
		want        skipRules
	}{
		{"a zero-window node", 2, alpha + 1, false, improving, skipRules{quietsLeft: 7, exchangeFloor: -200}},
		{"the deepest limited depth", 4, alpha + 1, false, improving, skipRules{quietsLeft: 19, exchangeFloor: -400}},
		{"not improving", 2, alpha + 1, false, notImproving, skipRules{quietsLeft: 3, exchangeFloor: -200}},
		{"not improving, deepest", 4, alpha + 1, false, notImproving, skipRules{quietsLeft: 9, exchangeFloor: -400}},
		{"one ply deeper", 5, alpha + 1, false, improving, skipNothing},
		{"not improving, one ply deeper", 5, alpha + 1, false, notImproving, skipNothing},
		{"a PV node", 2, alpha + 2, false, notImproving, skipNothing},
		{"a node in check", 2, alpha + 1, true, notImproving, skipNothing},
	}
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for _, c := range cases {
		s.frameAt(ply).inCheck, s.frameAt(ply).improvement = c.inCheck, c.trend
		if got := s.skipRulesAt(c.depth, ply, alpha, c.beta); got != c.want {
			t.Errorf("%s: rules %+v, want %+v", c.name, got, c.want)
		}
	}
}
