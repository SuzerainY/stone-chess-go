package gamereview

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

func TestTheRecheckDecidesTheClassInBothDirections(t *testing.T) {
	cases := []struct {
		name    string
		turn    turn
		recheck *lossRecheck
		want    []string
	}{
		{"unrechecked blunder stands", at(0, -300), nil, []string{"blunder@1=25.1"}},
		{"blunder demoted to mistake", at(0, -300), &lossRecheck{winLoss: 150}, []string{"mistake@1=15.0"}},
		{"recheck of 10.0 is a mistake", at(0, -300), &lossRecheck{winLoss: 100}, []string{"mistake@1=10.0"}},
		{"blunder reversed", at(0, -300), &lossRecheck{winLoss: 99}, []string{"reversed@1=blunder"}},
		{"mistake reversed", at(0, -150), &lossRecheck{winLoss: 0}, []string{"reversed@1=mistake"}},
		{"mistake upgraded to blunder", at(0, -150), &lossRecheck{winLoss: 300}, []string{"blunder@1=30.0"}},
		{
			"decided at 10M reverses", at(0, -300), &lossRecheck{winLoss: 300, decided: true},
			[]string{"reversed@1=blunder"},
		},
		{"8.2 unrechecked is no flag", at(0, -90), nil, nil},
		{"8.2 raised to a mistake", at(0, -90), &lossRecheck{winLoss: 120}, []string{"mistake@1=12.0"}},
		{"8.2 rechecked under 10 is no flag", at(0, -90), &lossRecheck{winLoss: 99}, nil},
		{"8.2 decided at 10M is no flag", at(0, -90), &lossRecheck{winLoss: 300, decided: true}, nil},
	}
	for _, c := range cases {
		r := oracleReview(drawn, c.turn)
		r.lossRechecks = map[int]lossRecheck{}
		if c.recheck != nil {
			r.lossRechecks[1] = *c.recheck
		}
		if got := flagSummaries(moveLossCheck(&r)); !slices.Equal(got, c.want) {
			t.Errorf("%s: flags %q, want %q", c.name, got, c.want)
		}
	}
}

func TestThePlayedMoveSearchIsCappedWhenShortOfDepthOrAtTheNodeCap(t *testing.T) {
	cases := []struct {
		line uciclient.Line
		want bool
	}{
		{uciclient.Line{Depth: 20, Nodes: 19_999}, false},
		{uciclient.Line{Depth: 19, Nodes: 1}, true},
		{uciclient.Line{Depth: 20, Nodes: 20_000}, true},
	}
	for _, c := range cases {
		if got := stoppedByCap(&c.line, 20, 20_000); got != c.want {
			t.Errorf("stoppedByCap(depth %d, nodes %d) = %t, want %t", c.line.Depth, c.line.Nodes, got, c.want)
		}
	}
}

func TestACappedRecheckOnlyRaisesTheClass(t *testing.T) {
	capped := func(loss tenths) *lossRecheck { return &lossRecheck{winLoss: loss, capped: true} }
	cases := []struct {
		name    string
		turn    turn
		recheck *lossRecheck
		want    []string
	}{
		{"mistake raised to blunder", at(0, -150), capped(300), []string{"blunder@1=30.0"}},
		{"8.2 raised to mistake", at(0, -90), capped(120), []string{"mistake@1=12.0"}},
		{"8.2 raised to blunder", at(0, -90), capped(300), []string{"blunder@1=30.0"}},
		{"8.2 under 10 stays unflagged", at(0, -90), capped(99), nil},
		{"mistake within its class keeps the pass loss", at(0, -150), capped(150), []string{"mistake@1=13.5"}},
		{"blunder never demoted", at(0, -300), capped(150), []string{"blunder@1=25.1"}},
		{"blunder never reversed", at(0, -300), capped(99), []string{"blunder@1=25.1"}},
		{"mistake never reversed", at(0, -150), capped(0), []string{"mistake@1=13.5"}},
		{
			"decided changes nothing", at(0, -150), &lossRecheck{winLoss: 300, capped: true, decided: true},
			[]string{"mistake@1=13.5"},
		},
	}
	for _, c := range cases {
		r := oracleReview(drawn, c.turn)
		r.lossRechecks = map[int]lossRecheck{1: *c.recheck}
		if got := flagSummaries(moveLossCheck(&r)); !slices.Equal(got, c.want) {
			t.Errorf("%s: flags %q, want %q", c.name, got, c.want)
		}
	}
}

func TestRecheckSummaryCountsEachOutcomeAndTheCappedShare(t *testing.T) {
	r := oracleReview(drawn,
		at(0, -300), at(0, -150), at(0, -300), at(0, -90), at(0, -300), at(0, -150), at(0, -90), at(0, -150))
	r.lossRechecks = map[int]lossRecheck{
		1: {winLoss: 150}, 3: {winLoss: 300}, 5: {winLoss: 50}, 7: {winLoss: 120},
		9: {winLoss: 50, capped: true}, 11: {winLoss: 120}, 13: {winLoss: 50}, 15: {winLoss: 300, capped: true},
	}
	var s table
	recheckSummary(&s, []review{r})
	recheckSummary(&s, nil)
	want := [][]string{
		{"recheck", "loss", "rechecked", "8"},
		{"recheck", "loss", "capped", "2"},
		{"recheck", "loss", "capped_upgraded", "1"},
		{"recheck", "loss", "upgraded", "3"},
		{"recheck", "loss", "demoted", "1"},
		{"recheck", "loss", "reversed", "1"},
		{"recheck", "loss", "capped_pct", "25.0"},
		{"recheck", "loss", "rechecked", "0"},
		{"recheck", "loss", "capped", "0"},
		{"recheck", "loss", "capped_upgraded", "0"},
		{"recheck", "loss", "upgraded", "0"},
		{"recheck", "loss", "demoted", "0"},
		{"recheck", "loss", "reversed", "0"},
		{"recheck", "loss", "capped_pct", "0.0"},
	}
	if !slices.EqualFunc(s.rows, want, slices.Equal) {
		t.Errorf("rows = %q, want %q", s.rows, want)
	}
}

func TestBatchRaisesAMoveOnACappedRecheck(t *testing.T) {
	afterE5 := "rnbqkbnr/pppp1ppp/8/4p3/8/5P2/PPPPP1PP/RNBQKBNR w KQkq -"
	out := batchOK(t, fakeOracleRun(t, fakeShort, scoresWithDeep(t, afterE5, "cp 300"), 1))
	if flags := strings.Split(readOutput(t, out, "flags.tsv"), "\n"); !hasFlag(flags, "game0001\t2\tblunder\t25.1\t") {
		t.Errorf("game0001 ply 2 at 9.1 not raised to a blunder by its capped recheck:\n%s", strings.Join(flags, "\n"))
	}
	if summary := readOutput(t, out, "summary.tsv"); !strings.Contains(summary, "recheck\tloss\tcapped_upgraded\t1\n") {
		t.Errorf("summary does not count 1 capped upgrade:\n%s", summary)
	}
}

func TestBatchKeepsThePassClassOfACappedRecheck(t *testing.T) {
	out := batchOK(t, fakeOracleRun(t, fakeShort, scoresFile, 1))
	flags := strings.Split(readOutput(t, out, "flags.tsv"), "\n")
	for _, want := range []string{"game0002\t3\tblunder\t42.7\t", "game0002\t7\tblunder\t42.7\t"} {
		if !hasFlag(flags, want) {
			t.Errorf("flags lack %q", want)
		}
	}
	if summary := readOutput(t, out, "summary.tsv"); !strings.Contains(summary, "recheck\tloss\tcapped\t3\n") {
		t.Errorf("summary does not count 3 capped rechecks:\n%s", summary)
	}
}

func TestLongestGamesGoFirstAndTiesKeepTheirOrder(t *testing.T) {
	reviews := make([]review, 4)
	for i, plies := range []int{2, 5, 5, 1} {
		reviews[i].moves = make([]move, plies)
	}
	if got, want := longestFirst(reviews), []int{1, 2, 0, 3}; !slices.Equal(got, want) {
		t.Errorf("longestFirst = %v, want %v", got, want)
	}
}

func TestLossTargetsStartAtSevenOutsideDecidedPositions(t *testing.T) {
	r := oracleReview(drawn, at(0, -75), at(0, -77), at(1000, 401), at(0, -300))
	var got []int
	for _, m := range lossTargets(&r) {
		got = append(got, m.number)
	}
	if want := []int{3, 7}; !slices.Equal(got, want) {
		t.Errorf("lossTargets = %v, want plies %v", got, want)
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

func withScoreLine(t *testing.T, path, line string) {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, string(text)+line+"\n")
}

func TestBatchReversesALossWhoseRecheckScoresAreDecided(t *testing.T) {
	afterNg1 := "rnbqkb1r/pppppppp/5n2/8/8/8/PPPPPPPP/RNBQKBNR b KQkq -"
	afterA3 := "rnbqkb1r/pppppppp/5n2/8/8/P4N2/1PPPPPPP/RNBQKB1R b KQkq -"
	path := scoresWithDeep(t, afterNg1, "cp -500")
	withScoreLine(t, path, afterA3+"\t\t\tcp -1000")
	flags := batchFlags(t, fakeOracleRun(t, fakeNormal, path, 1))
	if !hasFlag(flags, "game0002\t3\treversed\tblunder\t") {
		t.Errorf("a recheck at +1000 to +500 did not reverse game0002 ply 3:\n%s", strings.Join(flags, "\n"))
	}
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
	searchedAlone := func(l string) bool { return strings.HasSuffix(l, searchMovesWord+" f3g1") }
	if slices.ContainsFunc(oracleLog(t, run), searchedAlone) {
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
		"multipv 2: go nodes 10000":                           3,
		"multipv 2: go depth 20 nodes 20000 searchmoves f3g1": 2,
		"multipv 2: go depth 20 nodes 20000 searchmoves e7e5": 1,
		"multipv 1: go nodes 10000":                           1,
	}
	if !maps.Equal(seen, want) {
		t.Errorf("recheck searches %v, want %v", seen, want)
	}
}
