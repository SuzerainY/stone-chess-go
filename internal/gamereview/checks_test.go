package gamereview

import (
	"testing"
	"time"
)

func TestDepthCollapseNeedsShallowDepthTimeOnTheClockAChoiceAndNoMate(t *testing.T) {
	base := move{evaluated: true, eval: stoneEval{depth: 4}, clockBefore: 10*time.Second + time.Millisecond, legal: 2}
	cases := []struct {
		name string
		edit func(m *move)
		want bool
	}{
		{"collapsed", func(*move) {}, true},
		{"depth 5", func(m *move) { m.eval.depth = 5 }, false},
		{"exactly 10 s", func(m *move) { m.clockBefore = 10 * time.Second }, false},
		{"one legal move", func(m *move) { m.legal = 1 }, false},
		{"reported mate", func(m *move) { m.eval.score = mateScore(3) }, false},
		{"no eval", func(m *move) { m.evaluated = false }, false},
	}
	for _, c := range cases {
		m := base
		c.edit(&m)
		if got := collapsed(&m); got != c.want {
			t.Errorf("%s: collapsed = %t, want %t", c.name, got, c.want)
		}
	}
}

func TestDrawFromWinningNeedsARuleDrawAndPlus150(t *testing.T) {
	cases := []struct {
		end  string
		cp   int
		want int
	}{
		{endThreefold, 150, 1},
		{endFifty, 400, 1},
		{endStalemate, 150, 1},
		{endThreefold, 149, 0},
		{endInsufficient, 500, 0},
		{endAgreement, 500, 0},
	}
	for _, c := range cases {
		r := review{id: "x", end: c.end, moves: []move{{evaluated: true, eval: stoneEval{score: score{cp: c.cp}}}}}
		if got := len(drawFromWinningCheck(&r)); got != c.want {
			t.Errorf("%s at %d: %d flags, want %d", c.end, c.cp, got, c.want)
		}
	}
}

func TestTerminationIsFlaggedUnlessStoneWon(t *testing.T) {
	cases := []struct {
		end   string
		o     outcome
		stone int
		want  int
	}{
		{endTimeout, blackWon, 0, 1},
		{endTimeout, whiteWon, 0, 0},
		{endAbandoned, drawn, 1, 1},
		{endUnterminated, unfinished, unknownColour, 1},
		{endResign, blackWon, 0, 0},
		{endMate, blackWon, 0, 0},
	}
	for _, c := range cases {
		r := review{id: "x", end: c.end, outcome: c.o, stone: colourOf(c.stone)}
		if got := len(terminationCheck(&r)); got != c.want {
			t.Errorf("%s, outcome %d, stone %d: %d flags, want %d", c.end, c.o, c.stone, got, c.want)
		}
	}
}
