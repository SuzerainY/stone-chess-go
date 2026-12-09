package gamereview

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/uciclient"
)

func TestLossFlagTakesTheSmallerLossAndReversesUnderTen(t *testing.T) {
	cases := []struct {
		name    string
		turn    turn
		recheck []float64
		want    string
	}{
		{"unrechecked blunder stands", at(0, -300), nil, "blunder@1=25.1"},
		{"blunder demoted to mistake", at(0, -300), []float64{15}, "mistake@1=15.0"},
		{"recheck of exactly 10 stays a mistake", at(0, -300), []float64{10}, "mistake@1=10.0"},
		{"blunder reversed", at(0, -300), []float64{9.9}, "reversed@1=blunder"},
		{"mistake reversed", at(0, -150), []float64{0}, "reversed@1=mistake"},
		{"larger recheck keeps the pass loss", at(0, -150), []float64{30}, "mistake@1=13.5"},
	}
	for _, c := range cases {
		r := oracleReview(drawn, c.turn)
		r.lossRechecks = map[int]lossRecheck{}
		for _, loss := range c.recheck {
			r.lossRechecks[1] = lossRecheck{winLoss: loss}
		}
		if got := flagSummaries(moveLossCheck(&r)); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: flags %q, want %q", c.name, got, c.want)
		}
	}
}

func TestMateFlagIsReversedOnlyWhenTheRecheckRemovesTheContradiction(t *testing.T) {
	shallow := stoneEval{score: cp(0), depth: 9}
	mating := stoneEval{score: mateScore(3), depth: 9}
	cases := []struct {
		name    string
		eval    *stoneEval
		before  score
		recheck score
		want    string
	}{
		{"longer mate beyond Stone's depth", &shallow, mateScore(2), mateScore(6), "reversed@1=mate_contradiction"},
		{"longer mate within Stone's depth", &shallow, mateScore(2), mateScore(4), "mate_contradiction@1=0 depth 9"},
		{"Stone's mate found longer", &mating, cp(900), mateScore(5), "reversed@1=mate_contradiction"},
		{"Stone's mate unconfirmed at +1000", &mating, cp(900), cp(1000), "mate_contradiction@1=#3 depth 9"},
	}
	for _, c := range cases {
		r := oracleReview(drawn, turn{before: c.before, eval: c.eval})
		r.mateRechecks = map[int]oracleLine{1: {score: c.recheck}}
		if got := flagSummaries(mateContradictionCheck(&r)); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: flags %q, want %q", c.name, got, c.want)
		}
	}
}

func TestReadLinesFallsBackToBestMoveAndAllowsAnEmptySecondLine(t *testing.T) {
	result := uciclient.Result{BestMove: "e2e4", Lines: []uciclient.Line{{Depth: 7}, {Depth: 6}}}
	lines, err := readLines(startFEN, &result)
	want := []oracleLine{{move: "e2e4", depth: 7}, {depth: 6}}
	if err != nil || !slices.Equal(lines, want) {
		t.Errorf("readLines = %+v, %v; want %+v", lines, err, want)
	}
}

func TestReadLinesRejectsIllegalMovesAndMissingScores(t *testing.T) {
	cases := []struct {
		name   string
		result uciclient.Result
		want   error
	}{
		{"no lines", uciclient.Result{BestMove: "e2e4"}, errNoScore},
		{"illegal first line", uciclient.Result{Lines: []uciclient.Line{{PV: []string{"e2e5"}}}}, errOracleMove},
		{"no first move", uciclient.Result{Lines: []uciclient.Line{{}}}, errOracleMove},
		{
			"illegal second line",
			uciclient.Result{Lines: []uciclient.Line{{PV: []string{"e2e4"}}, {PV: []string{"e2e5"}}}},
			errOracleMove,
		},
	}
	for _, c := range cases {
		if _, err := readLines(startFEN, &c.result); !errors.Is(err, c.want) {
			t.Errorf("%s: readLines = %v, want %v", c.name, err, c.want)
		}
	}
}

func scoresWithDeep(t *testing.T, key, deep string) string {
	t.Helper()
	text, err := os.ReadFile(scoresFile)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	found := false
	for line := range strings.Lines(string(text)) {
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, key+"\t") {
			line, found = line+"\t"+deep, true
		}
		out.WriteString(line + "\n")
	}
	if !found {
		t.Fatalf("%s has no line for %q", scoresFile, key)
	}
	path := filepath.Join(t.TempDir(), "scores.tsv")
	writeFile(t, path, out.String())
	return path
}

func batchFlags(t *testing.T, run *oracleRun) []string {
	t.Helper()
	return strings.Split(readOutput(t, batchOK(t, run), "flags.tsv"), "\n")
}

func hasFlag(flags []string, prefix string) bool {
	return slices.ContainsFunc(flags, func(f string) bool { return strings.HasPrefix(f, prefix) })
}

func TestBatchReversesALossWhenTheRecheckRanksThePlayedMoveFirst(t *testing.T) {
	afterNg1 := "rnbqkb1r/pppppppp/5n2/8/8/8/PPPPPPPP/RNBQKBNR b KQkq -"
	run := fakeOracleRun(t, fakeNormal, scoresWithDeep(t, afterNg1, "cp -50"), 1)
	flags := batchFlags(t, run)
	for _, want := range []string{"game0002\t3\treversed\tblunder\t", "game0002\t7\treversed\tblunder\t"} {
		if !hasFlag(flags, want) {
			t.Errorf("flags lack %q", want)
		}
	}
	if slices.ContainsFunc(oracleLog(t, run), func(l string) bool { return strings.Contains(l, searchMovesWord) }) {
		t.Error("oracle searched the played move alone although it was the first line")
	}
}

func TestBatchReversesAMateContradictionTheRecheckPutsBeyondStonesDepth(t *testing.T) {
	flags := batchFlags(t, fakeOracleRun(t, fakeNormal, scoresWithDeep(t, "k7/8/8/8/8/8/6PP/r1R4K b - -", "mate 3"), 1))
	reversed, kept := "game0004\t1\treversed\tmate_contradiction\t", "game0004\t1\tmate_contradiction"
	if !hasFlag(flags, reversed) || hasFlag(flags, kept) {
		t.Errorf("game0004 mate contradiction not reversed:\n%s", strings.Join(flags, "\n"))
	}
}

func TestBatchSearchesThePassAtOneLineAndEachRecheckAtItsOwn(t *testing.T) {
	run := fakeOracleRun(t, fakeNormal, scoresFile, 1)
	batchOK(t, run)
	multiPV := "1"
	seen := map[string]int{}
	for _, line := range oracleLog(t, run) {
		if value, ok := strings.CutPrefix(line, multiPVSetting); ok {
			multiPV = value
		}
		if strings.HasPrefix(line, "go ") && line != "go nodes 1000" {
			seen["multipv "+multiPV+": "+line]++
		}
		if line == "go nodes 1000" && multiPV != "1" {
			t.Errorf("pass searched at multipv %s", multiPV)
		}
	}
	want := map[string]int{
		"multipv 2: go nodes 10000":               2,
		"multipv 2: go depth 20 searchmoves f3g1": 2,
		"multipv 1: go nodes 10000":               1,
	}
	if !maps.Equal(seen, want) {
		t.Errorf("recheck searches %v, want %v", seen, want)
	}
}
