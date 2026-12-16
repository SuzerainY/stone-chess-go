package search

import (
	"testing"
	"time"
)

func TestMovesAreSkippedOnlyAtAShallowZeroWindowNodeOutOfCheck(t *testing.T) {
	const ply, alpha = 2, 1000
	cases := []struct {
		name        string
		depth, beta int
		inCheck     bool
		want        skipRules
	}{
		{"a zero-window node", 2, alpha + 1, false, skipRules{7, -200, 300}},
		{"the deepest limited depth", 4, alpha + 1, false, skipRules{19, -400, 500}},
		{"one ply deeper", 5, alpha + 1, false, skipNothing},
		{"a PV node", 2, alpha + 2, false, skipNothing},
		{"a node in check", 2, alpha + 1, true, skipNothing},
	}
	p := positionAfter(t, quietLeavesFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for _, c := range cases {
		s.frames[ply].inCheck = c.inCheck
		if got := s.skipRulesAt(&p, c.depth, ply, alpha, c.beta); got != c.want {
			t.Errorf("%s: rules %+v, want %+v", c.name, got, c.want)
		}
	}
}
