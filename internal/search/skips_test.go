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
		want        skipRules
	}{
		{"a zero-window node", 2, alpha + 1, false, skipRules{quietsLeft: 7, exchangeFloor: -200}},
		{"the deepest limited depth", 4, alpha + 1, false, skipRules{quietsLeft: 19, exchangeFloor: -400}},
		{"one ply deeper", 5, alpha + 1, false, skipNothing},
		{"a PV node", 2, alpha + 2, false, skipNothing},
		{"a node in check", 2, alpha + 1, true, skipNothing},
	}
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for _, c := range cases {
		s.frameAt(ply).inCheck = c.inCheck
		if got := s.skipRulesAt(c.depth, ply, alpha, c.beta); got != c.want {
			t.Errorf("%s: rules %+v, want %+v", c.name, got, c.want)
		}
	}
}
