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

func drawnReview(rules ruleSet, halfmove int, stoneScores []score) review {
	r := review{id: "x", rules: rules, state: finalState{halfmove: halfmove}}
	for i, sc := range stoneScores {
		r.moves = append(r.moves,
			move{number: 2*i + 1, colour: r.stone, evaluated: true, eval: stoneEval{score: sc}},
			move{number: 2*i + 2, colour: r.opponent()},
		)
	}
	return r
}

func cps(values ...int) []score {
	scores := make([]score, len(values))
	for i, cp := range values {
		scores[i] = score{cp: cp}
	}
	return scores
}

func repeated(cp, n int) []int {
	values := make([]int, n)
	for i := range values {
		values[i] = cp
	}
	return values
}

func TestDrawFromWinningFlagsAPlateauBeforeTheDrawWasSeen(t *testing.T) {
	plateau := append(repeated(555, 35), repeated(0, 5)...)
	r := drawnReview(ruleThreefold|ruleFifty, 80, cps(plateau...))
	flags := drawFromWinningCheck(&r)
	if len(flags) != 1 || flags[0].ply != 1 || flags[0].value != "35" || flags[0].threshold != "3" {
		t.Errorf("flags = %+v, want one at ply 1 with 35 winning moves", flags)
	}
}

func TestDrawFromWinningWindow(t *testing.T) {
	early := append(repeated(400, 15), repeated(0, 10)...)
	cases := []struct {
		name     string
		halfmove int
		scores   []int
		wantPly  int
	}{
		{"since the last capture", 50, early, 1},
		{"capture late, last ten moves level", 0, early, 0},
		{"last ten moves reach before the capture", 4, append(repeated(0, 20), 400, 400, 400, 0, 0), 41},
		{"tenth-to-last move", 0, append(append(repeated(0, 10), 400, 400, 400), repeated(0, 7)...), 21},
		{"Stone's own capture is outside", 21, append(append(repeated(0, 19), 400, 400, 400), repeated(0, 8)...), 0},
		{"the move after it is inside", 21, append(append(repeated(0, 20), 400, 400, 400), repeated(0, 7)...), 41},
		{"single spike", 50, append(append(repeated(0, 10), 900), repeated(0, 14)...), 0},
		{"defended draw", 50, append(repeated(65, 20), repeated(0, 5)...), 0},
		{"two winning moves", 50, append(repeated(0, 20), 150, 150, 149, 0, 0), 0},
		{"three winning moves", 50, append(repeated(0, 20), 150, 150, 150, 0, 0), 41},
	}
	for _, c := range cases {
		r := drawnReview(ruleFifty, c.halfmove, cps(c.scores...))
		flags := drawFromWinningCheck(&r)
		if got := firstPly(flags); got != c.wantPly {
			t.Errorf("%s: flags = %+v, want first ply %d", c.name, flags, c.wantPly)
		}
	}
}

func firstPly(flags []flag) int {
	if len(flags) == 0 {
		return 0
	}
	return flags[0].ply
}

func TestDrawFromWinningCountsWinningMatesAndOnlyRuleDraws(t *testing.T) {
	win, loss := mateScore(3), mateScore(-3)
	cases := []struct {
		name   string
		rules  ruleSet
		scores []score
		want   int
	}{
		{"winning mates", ruleThreefold, []score{win, win, win}, 1},
		{"losing mates", ruleThreefold, []score{loss, loss, loss}, 0},
		{"stalemate", ruleStalemate, cps(200, 200, 200), 1},
		{"insufficient", ruleInsufficient, cps(200, 200, 200), 1},
		{"agreement", 0, cps(200, 200, 200), 0},
		{"mate", ruleMate, cps(200, 200, 200), 0},
	}
	for _, c := range cases {
		r := drawnReview(c.rules, 0, c.scores)
		if got := len(drawFromWinningCheck(&r)); got != c.want {
			t.Errorf("%s: %d flags, want %d", c.name, got, c.want)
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
