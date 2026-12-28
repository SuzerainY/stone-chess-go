package gamereview

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type turn struct {
	before, after score
	eval          *stoneEval
	fullmove      int
	halfmove      int
	clock         time.Duration
}

func cp(n int) score {
	return centipawnScore(n)
}

func at(before, after int) turn {
	return turn{before: cp(before), after: cp(after)}
}

func oracleReview(o outcome, turns ...turn) review {
	r := review{id: "x", stone: chess.White, outcome: o, timeControl: timeControl{base: 3 * time.Minute}}
	for i, t := range turns {
		stone := move{
			number: 2*i + 1, colour: chess.White, fullmove: cmp.Or(t.fullmove, i+1), halfmove: t.halfmove,
			clockBefore: cmp.Or(t.clock, time.Minute),
		}
		if t.eval != nil {
			stone.eval, stone.evaluated = *t.eval, true
		}
		r.moves = append(r.moves, stone, move{number: 2*i + 2, colour: chess.Black})
		r.oracle = append(r.oracle, oracleEval{score: t.before}, oracleEval{score: t.after.negated()})
	}
	r.oracle = append(r.oracle, oracleEval{})
	return r
}

func flagSummaries(flags []flag) []string {
	var out []string
	for _, f := range flags {
		out = append(out, f.check+"@"+strconv.Itoa(f.ply)+"="+f.value)
	}
	return out
}

func TestWinPercentFollowsLichessAndItsClamp(t *testing.T) {
	cases := map[int]string{0: "50.0", 1000: "97.5", -1000: "2.5", 300: "75.1"}
	for cp, want := range cases {
		if got := toTenths(winPercent(cp)).String(); got != want {
			t.Errorf("winPercent(%d) = %s, want %s", cp, got, want)
		}
	}
	if sum := winPercent(237) + winPercent(-237); math.Abs(sum-100) > 1e-9 {
		t.Errorf("winPercent is not symmetric: %v", sum)
	}
}

func TestTenthsRoundToTheDecimalTheyPrint(t *testing.T) {
	cases := map[float64]string{0: "0.0", 0.04: "0.0", 9.96: "10.0", 19.94: "19.9", 19.96: "20.0", 100: "100.0"}
	for x, want := range cases {
		if got := toTenths(x).String(); got != want {
			t.Errorf("toTenths(%v) = %s, want %s", x, got, want)
		}
	}
	if got := blunderLoss.unitsText(); got != "20" {
		t.Errorf("blunder threshold prints %s, want 20", got)
	}
}

func TestMoveLossFlagsMistakesAndBlundersOutsideDecidedGames(t *testing.T) {
	cases := []struct {
		name  string
		turn  turn
		check string
	}{
		{"9.90 shows 9.9", at(0, -109), ""},
		{"9.99 shows 10.0 and is a mistake", at(0, -110), checkMistake},
		{"19.91 shows 19.9", at(0, -229), checkMistake},
		{"19.99 shows 20.0 and is a blunder", at(0, -230), checkBlunder},
		{"sign hole", at(500, -500), checkBlunder},
		{"won both sides of 400", at(1000, 401), ""},
		{"won before, 400 after", at(1000, 400), checkMistake},
		{"lost both sides of -400", at(-401, -1000), ""},
		{"-400 before, lost after", at(-400, -1000), checkMistake},
		{"mate thrown away", turn{before: mateScore(3), after: cp(0)}, checkBlunder},
		{"a gain", at(-300, 300), ""},
	}
	for _, c := range cases {
		r := oracleReview(drawn, c.turn)
		flags := moveLossCheck(&r)
		got := ""
		if len(flags) == 1 {
			got = flags[0].check
		}
		if got != c.check || len(flags) > 1 {
			t.Errorf("%s: flags %q, want %q", c.name, flagSummaries(flags), c.check)
		}
	}
}

func blindTurn(stoneCP, oracleCP int) turn {
	return turn{before: cp(oracleCP), after: cp(oracleCP), eval: &stoneEval{score: cp(stoneCP), depth: 10}}
}

func TestEvalBlindnessNeedsThreeConsecutiveGapsOf150(t *testing.T) {
	gap, near, under := blindTurn(150, 0), blindTurn(149, 0), blindTurn(0, 150)
	decided := blindTurn(-1000, 450)
	unevaluated := at(300, 300)
	cases := []struct {
		name  string
		turns []turn
		want  []string
	}{
		{"three gaps", []turn{gap, gap, gap}, []string{"eval_blindness@1=3"}},
		{"gap of 149 ends it", []turn{gap, gap, near}, nil},
		{
			"two runs",
			[]turn{gap, gap, gap, near, gap, gap, gap, gap},
			[]string{"eval_blindness@1=3", "eval_blindness@9=4"},
		},
		{"decided moves break a run", []turn{gap, decided, gap, gap}, nil},
		{"a move without an eval breaks a run", []turn{gap, gap, unevaluated, gap}, nil},
		{"negative gap", []turn{under, under, under}, []string{"eval_blindness@1=3"}},
	}
	for _, c := range cases {
		r := oracleReview(drawn, c.turns...)
		if got := flagSummaries(evalBlindnessCheck(&r)); !slices.Equal(got, c.want) {
			t.Errorf("%s: flags %q, want %q", c.name, got, c.want)
		}
	}
}

func TestOpeningFlagsTheFirstStoneMoveToMinus70ByMove12(t *testing.T) {
	cases := []struct {
		name  string
		turns []turn
		want  []string
	}{
		{"move 12 at -70", []turn{{after: cp(-70), fullmove: 12}}, []string{"opening@1=-70"}},
		{"-69", []turn{{after: cp(-69), fullmove: 12}}, nil},
		{"move 13", []turn{{after: cp(-500), fullmove: 13}}, nil},
		{"first only", []turn{{after: cp(-80), fullmove: 5}, {after: cp(-90), fullmove: 6}}, []string{"opening@1=-80"}},
	}
	for _, c := range cases {
		r := oracleReview(drawn, c.turns...)
		if got := flagSummaries(openingCheck(&r)); !slices.Equal(got, c.want) {
			t.Errorf("%s: flags %q, want %q", c.name, got, c.want)
		}
	}
}

func TestNoProgressNeedsPlus300AndFortyQuietHalfmoves(t *testing.T) {
	cases := []struct {
		name  string
		turns []turn
		want  []string
	}{
		{"edge", []turn{{before: cp(300), halfmove: 40}}, []string{"no_progress@1=40"}},
		{"299", []turn{{before: cp(299), halfmove: 60}}, nil},
		{"39 halfmoves", []turn{{before: cp(900), halfmove: 39}}, nil},
		{
			"first only",
			[]turn{{before: cp(400), halfmove: 50}, {before: cp(400), halfmove: 52}},
			[]string{"no_progress@1=50"},
		},
	}
	for _, c := range cases {
		r := oracleReview(drawn, c.turns...)
		if got := flagSummaries(noProgressCheck(&r)); !slices.Equal(got, c.want) {
			t.Errorf("%s: flags %q, want %q", c.name, got, c.want)
		}
	}
}

func repeatTurn(t *turn, n int) []turn {
	turns := make([]turn, n)
	for i := range turns {
		turns[i] = *t
	}
	return turns
}

func TestConversionAndSaveNeedTenConsecutiveMovesAndTheResult(t *testing.T) {
	ahead, behind, level := at(300, 300), at(-300, -300), at(299, 299)
	cases := []struct {
		name  string
		o     outcome
		turns []turn
		check func(*review) []flag
		want  []string
	}{
		{"conversion drawn", drawn, repeatTurn(&ahead, 10), conversionCheck, []string{"conversion@1=10"}},
		{"conversion lost", blackWon, repeatTurn(&ahead, 12), conversionCheck, []string{"conversion@1=12"}},
		{"converted", whiteWon, repeatTurn(&ahead, 10), conversionCheck, nil},
		{"nine moves", drawn, repeatTurn(&ahead, 9), conversionCheck, nil},
		{"299", drawn, repeatTurn(&level, 10), conversionCheck, nil},
		{
			"second run", drawn, append(append(repeatTurn(&ahead, 9), level), repeatTurn(&ahead, 10)...),
			conversionCheck,
			[]string{"conversion@21=10"},
		},
		{"save drawn", drawn, repeatTurn(&behind, 10), saveCheck, []string{"save@1=10"}},
		{"save won", whiteWon, repeatTurn(&behind, 10), saveCheck, []string{"save@1=10"}},
		{"lost", blackWon, repeatTurn(&behind, 10), saveCheck, nil},
		{"unfinished", unfinished, repeatTurn(&behind, 10), saveCheck, nil},
	}
	for _, c := range cases {
		r := oracleReview(c.o, c.turns...)
		if got := flagSummaries(c.check(&r)); !slices.Equal(got, c.want) {
			t.Errorf("%s: flags %q, want %q", c.name, got, c.want)
		}
	}
}

func TestRuleDrawReportsTheOracleAtTheDrawWindowStart(t *testing.T) {
	turns := make([]turn, 12)
	for i := range turns {
		turns[i] = at(100*i, 0)
	}
	cases := []struct {
		name     string
		rules    ruleSet
		halfmove int
		want     []string
	}{
		{"ten Stone moves back", ruleInsufficient, 6, []string{"rule_draw@5=200"}},
		{"since the last capture", ruleFifty, 24, []string{"rule_draw@1=0"}},
		{"threefold", ruleThreefold, 0, []string{"rule_draw@5=200"}},
		{"stalemate", ruleStalemate, 0, []string{"rule_draw@5=200"}},
		{"not a rule draw", 0, 0, nil},
		{"mate", ruleMate, 0, nil},
	}
	for _, c := range cases {
		r := oracleReview(drawn, turns...)
		r.rules, r.state.halfmove = c.rules, c.halfmove
		if got := flagSummaries(ruleDrawCheck(&r)); !slices.Equal(got, c.want) {
			t.Errorf("%s: flags %q, want %q", c.name, got, c.want)
		}
	}
}

func TestMateContradictions(t *testing.T) {
	cases := []struct {
		name   string
		stone  stoneEval
		oracle score
		want   bool
	}{
		{"mating in 3 seen at depth 5", stoneEval{score: cp(200), depth: 5}, mateScore(3), true},
		{"mating in 3 beyond depth 4", stoneEval{score: cp(200), depth: 4}, mateScore(3), false},
		{"mated in 3 seen at depth 6", stoneEval{score: cp(-200), depth: 6}, mateScore(-3), true},
		{"mated in 3 beyond depth 5", stoneEval{score: cp(-200), depth: 5}, mateScore(-3), false},
		{"both mate", stoneEval{score: mateScore(3), depth: 9}, mateScore(3), false},
		{"Stone's mate shorter", stoneEval{score: mateScore(2), depth: 9}, mateScore(5), false},
		{"Stone mated sooner", stoneEval{score: mateScore(-2), depth: 9}, mateScore(-4), false},
		{"Stone's mate unconfirmed", stoneEval{score: mateScore(2), depth: 9}, cp(1000), true},
		{"Stone's mate for the wrong side", stoneEval{score: mateScore(2), depth: 9}, mateScore(-1), true},
		{"no mates", stoneEval{score: cp(50), depth: 30}, cp(-900), false},
	}
	for _, c := range cases {
		if got := contradicts(c.stone, c.oracle); got != c.want {
			t.Errorf("%s: contradicts = %t, want %t", c.name, got, c.want)
		}
	}
}

func TestMateContradictionNeverFlagsAMoveWithoutAnEval(t *testing.T) {
	shallow := stoneEval{score: cp(0), depth: 9}
	r := oracleReview(drawn, turn{before: mateScore(2)}, turn{before: mateScore(2), eval: &shallow})
	want := []string{"mate_contradiction@3=0 depth 9"}
	if got := flagSummaries(mateContradictionCheck(&r)); !slices.Equal(got, want) {
		t.Errorf("flags %q, want %q", got, want)
	}
}

func TestOracleGameColumns(t *testing.T) {
	ahead := at(300, 300)
	turns := repeatTurn(&ahead, 12)
	turns[11].after = cp(-40)
	r := oracleReview(drawn, turns...)
	if got, want := oracleGameRow(&r), []string{"-40", "1", ""}; !slices.Equal(got, want) {
		t.Errorf("oracleGameRow = %q, want %q", got, want)
	}
}
