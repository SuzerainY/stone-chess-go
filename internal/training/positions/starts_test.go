package positions

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/notation"
	"github.com/SuzerainY/stone-chess-go/internal/search"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

const (
	castledOppositeWays = "e2e4 e7e5 g1f3 b8c6 f1c4 d7d6 e1g1 c8e6 d2d3 d8d7 b1c3 e8c8 "
	knightShuffle       = "c3b1 g8f6 b1c3 f6g8 "
	attackGameNumber    = 1
	drawSeed            = 3
	drawPerPool         = 10
	thinShieldFEN       = "3q2k1/ppp4p/8/6N1/8/3Q4/5PPP/6K1 w - - 0 1"
	bothWaysFEN         = "1k1q4/p7/8/2N5/8/5Q2/5PPP/6K1 w - - 0 1"
)

func attackGame(t *testing.T, number uint64) selfplay.Game {
	t.Helper()
	moves := castledOppositeWays + strings.Repeat(knightShuffle, 2) + "h2h3 h7h6 " + strings.Repeat(knightShuffle, 8)
	g := gameOf(t, number, moves)
	for i := range g.Scores {
		g.Scores[i] = i + testRecipe.RandomPlies
	}
	return g
}

func TestOppositeWingsNeedEachKingOnItsOwnTwoRanksOnOppositeWings(t *testing.T) {
	cases := []struct {
		fen  string
		want bool
	}{
		{"2kr3r/ppp2ppp/8/8/8/8/PPP2PPP/5RK1 w - - 0 1", true},
		{"5rk1/ppp2ppp/8/8/8/8/PPP2PPP/1KR5 w - - 0 1", true},
		{"2r5/1pp2ppp/1k6/8/8/8/PPP2PPP/5RK1 w - - 0 1", false},
		{"5rk1/ppp2ppp/8/8/8/8/PPP2PPP/5RK1 w - - 0 1", false},
		{"3k3r/ppp2ppp/8/8/8/8/PPP2PPP/5RK1 w - - 0 1", false},
		{"2kr3r/ppp2ppp/8/8/8/6K1/PPP2PPP/5R2 w - - 0 1", false},
	}
	for _, c := range cases {
		p := positionOf(t, c.fen)
		if got := oppositeWings(&p); got != c.want {
			t.Errorf("%s: opposite wings %v, want %v", c.fen, got, c.want)
		}
	}
}

func TestAThinShieldNeedsAWingKingAtMostOneShieldPawnAndTheTermsTwoAttackers(t *testing.T) {
	cases := []struct {
		name, fen string
		want      bool
	}{
		{"one shield pawn, queen and knight", thinShieldFEN, true},
		{"two shield pawns", "3q2k1/ppp3pp/8/6N1/8/3Q4/5PPP/6K1 w - - 0 1", false},
		{"a shield pawn on the third rank", "3q2k1/ppp4p/6p1/6N1/8/3Q4/5PPP/6K1 w - - 0 1", false},
		{"one attacker", "3q2k1/ppp4p/8/8/8/3Q4/5PPP/6K1 w - - 0 1", false},
		{"two attackers but no queen", "3q2k1/ppp4p/8/6N1/8/3B4/5PPP/6K1 w - - 0 1", false},
		{"king in the centre", "3qk3/ppp4p/8/6N1/8/3Q4/5PPP/6K1 w - - 0 1", false},
		{"king off its first two ranks", "3q4/ppp4p/7k/6N1/8/3Q4/5PPP/6K1 w - - 0 1", false},
	}
	for _, c := range cases {
		p := positionOf(t, c.fen)
		if got := thinShield(&p); got != c.want {
			t.Errorf("%s: thin shield %v, want %v", c.name, got, c.want)
		}
	}
}

func TestAStartNeedsBothQueens(t *testing.T) {
	cases := []struct {
		fen  string
		want bool
	}{
		{"2kr3r/pppq1ppp/8/8/8/8/PPPQ1PPP/5RK1 w - - 0 1", true},
		{"2kr3r/ppp2ppp/8/8/8/8/PPPQ1PPP/5RK1 w - - 0 1", false},
		{"2kr3r/pppq1ppp/8/8/8/8/PPP2PPP/5RK1 w - - 0 1", false},
	}
	g := selfplay.Game{Number: attackGameNumber}
	for _, c := range cases {
		p := positionOf(t, c.fen)
		m, err := notation.ParseUCI(&p, "a2a3")
		if err != nil {
			t.Fatal(err)
		}
		var found [NumPools]Start
		var seen [NumPools]bool
		markFirst(&found, &seen, &played{position: &p, move: m}, &g, 0)
		if seen[OppositeWings] != c.want {
			t.Errorf("%s: a start %v, want %v", c.fen, seen[OppositeWings], c.want)
		}
	}
}

func TestAGameOnBothRulesGivesItsOppositeWingsStart(t *testing.T) {
	p := positionOf(t, bothWaysFEN)
	if !oppositeWings(&p) || !thinShield(&p) {
		t.Fatalf("%s should meet both rules", bothWaysFEN)
	}
	both := [NumPools]Start{{Pool: OppositeWings}, {Pool: ThinShield}}
	for _, c := range []struct {
		seen [NumPools]bool
		want Pool
	}{{[NumPools]bool{true, true}, OppositeWings}, {[NumPools]bool{false, true}, ThinShield}} {
		if s, ok := preferred(&both, &c.seen); !ok || s.Pool != c.want {
			t.Errorf("seen %v: pool %v, %v, want %v", c.seen, s.Pool, ok, c.want)
		}
	}
}

func TestFirstAttackTakesTheFirstPassingPositionFromPly20To50WithItsOwnScore(t *testing.T) {
	cases := []struct {
		unmated int
		want    int
	}{
		{FirstStartPly, FirstStartPly},
		{FirstStartPly + 1, FirstStartPly + 1},
		{LastStartPly, LastStartPly},
		{LastStartPly + 1, 0},
	}
	for _, c := range cases {
		g := attackGame(t, attackGameNumber)
		for i := range g.Scores[:c.unmated-testRecipe.RandomPlies] {
			g.Scores[i] = search.MateBound
		}
		s, ok := FirstAttack(&g, &testRecipe)
		if ok != (c.want != 0) || len(s.Moves) != c.want {
			t.Fatalf("mates before ply %d: a start %v after %d plies, want %d", c.unmated, ok, len(s.Moves), c.want)
		}
		if ok && (s.Score != len(s.Moves) || s.Pool != OppositeWings || !slices.Equal(s.Moves, g.Moves[:c.want])) {
			t.Errorf("mates before ply %d: %+v should be the first %d plies, scored before its move",
				c.unmated, s, c.want)
		}
	}
}

func TestFirstAttackSkipsHeldOutGames(t *testing.T) {
	g := attackGame(t, HeldOutEvery)
	if s, ok := FirstAttack(&g, &testRecipe); ok {
		t.Errorf("held-out game %d gave a start: %+v", g.Number, s)
	}
}

func TestAStartLineReadsBack(t *testing.T) {
	g := attackGame(t, attackGameNumber)
	s, ok := FirstAttack(&g, &testRecipe)
	if !ok {
		t.Fatal("the attack game gave no start")
	}
	again, err := ParseStart(s.Line())
	if err != nil || !reflect.DeepEqual(again, s) {
		t.Errorf("%q read back as %+v, %v; want %+v", s.Line(), again, err, s)
	}
}

func TestParseStartRefusesMalformedLines(t *testing.T) {
	for _, line := range []string{
		"",
		"O 1 0",
		"X 1 0 0",
		"OS 1 0 0",
		"O -1 0 0",
		"O 1 x 0",
		"O 1 0 x",
		"O 1 2 0 e2e4",
		"O 1 1 0 e2e5",
	} {
		if s, err := ParseStart(line); err == nil {
			t.Errorf("%q read as %+v", line, s)
		}
	}
}

func FuzzParseStart(f *testing.F) {
	f.Add("O 1 2 13 e2e4 e7e5")
	f.Add("S 7 0 -200")
	f.Fuzz(func(t *testing.T, line string) {
		s, err := ParseStart(line)
		if err != nil {
			return
		}
		if again, err := ParseStart(s.Line()); err != nil || !reflect.DeepEqual(again, s) {
			t.Fatalf("%q read as a start that does not read back: %v", line, err)
		}
	})
}

func syntheticStarts(pool Pool, n int, scores ...int) []Start {
	starts := make([]Start, n)
	for i := range starts {
		starts[i] = Start{Pool: pool, Game: uint64(i), Score: scores[i%len(scores)], key: fmt.Sprintf("%v%d", pool, i)}
	}
	return starts
}

func poolCounts(starts []Start) [NumPools]int {
	var counts [NumPools]int
	for _, s := range starts {
		counts[s.Pool]++
	}
	return counts
}

func TestDrawStartsTakesPerPoolFromEachAndFillsAShortPoolFromTheOther(t *testing.T) {
	cases := []struct {
		have, want [NumPools]int
	}{
		{[NumPools]int{30, 30}, [NumPools]int{10, 10}},
		{[NumPools]int{4, 30}, [NumPools]int{4, 16}},
		{[NumPools]int{30, 4}, [NumPools]int{16, 4}},
		{[NumPools]int{4, 5}, [NumPools]int{4, 5}},
	}
	for _, c := range cases {
		candidates := append(syntheticStarts(OppositeWings, c.have[0], 0), syntheticStarts(ThinShield, c.have[1], 0)...)
		if got := poolCounts(DrawStarts(candidates, drawPerPool, drawSeed)); got != c.want {
			t.Errorf("pools of %v: drew %v, want %v", c.have, got, c.want)
		}
	}
}

func TestDrawStartsKeepsScoresWithin200(t *testing.T) {
	candidates := syntheticStarts(OppositeWings, 4, -StartMaxScore-1, -StartMaxScore, StartMaxScore, StartMaxScore+1)
	var scores []int
	for _, s := range DrawStarts(candidates, drawPerPool, drawSeed) {
		scores = append(scores, s.Score)
	}
	slices.Sort(scores)
	if want := []int{-StartMaxScore, StartMaxScore}; !slices.Equal(scores, want) {
		t.Errorf("drew scores %v, want %v", scores, want)
	}
}

func TestDrawStartsCountsAPositionOnceAcrossPools(t *testing.T) {
	first := syntheticStarts(OppositeWings, 1, 0)
	again := syntheticStarts(ThinShield, 1, 0)
	again[0].key, again[0].Game = first[0].key, first[0].Game+1
	drawn := DrawStarts(append(first, again...), drawPerPool, drawSeed)
	if len(drawn) != 1 || !reflect.DeepEqual(drawn[0], first[0]) {
		t.Errorf("drew %+v, want only %+v", drawn, first[0])
	}
}

func TestDrawStartsIsAFunctionOfItsSeed(t *testing.T) {
	candidates := append(syntheticStarts(OppositeWings, 30, 0), syntheticStarts(ThinShield, 30, 0)...)
	once := DrawStarts(candidates, drawPerPool, drawSeed)
	if again := DrawStarts(candidates, drawPerPool, drawSeed); !reflect.DeepEqual(again, once) {
		t.Error("the same seed drew different starts")
	}
	if other := DrawStarts(candidates, drawPerPool, drawSeed+1); reflect.DeepEqual(other, once) {
		t.Error("another seed drew the same starts")
	}
}
