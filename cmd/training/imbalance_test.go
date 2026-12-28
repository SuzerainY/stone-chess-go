package main

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/imbalance"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
)

const (
	fakeReferenceEnv = "TRAINING_FAKE_REFERENCE"
	queenVsRooksFEN  = "1r2k2r/ppp5/8/8/8/8/PPP5/3QK3 w - - 0 1"
	queenVsRooksPGN  = "[SetUp \"1\"]\n[FEN \"" + queenVsRooksFEN + "\"]\n\n" +
		"1. a3 a6 2. b3 b6 3. c3 c6 4. c4 c5 5. Kf1 Kf8 6. Kg1 Kg8 7. Kg2 Kh7 8. Kf2 Kg6 " +
		"9. Ke2 Kf6 10. Kd2 Ke6 11. Ke3 Kf5 12. Kf3 Kg5 *\n"
	toyNet         = "../../internal/eval/nnue/testdata/toy-256.nnue"
	toyScale       = "145"
	testK          = "0.00692"
	storedBaseline = "1234"
)

var fakeReferenceAnswers = map[string]string{
	"uci": "id name fake\noption name Threads type spin default 1 min 1 max 512\n" +
		"option name UCI_ShowWDL type check default false\nuciok\n",
	"isready": "readyok\n",
	"go":      "info depth 1 score cp 10 wdl 250 500 250 pv e2e4\nbestmove e2e4\n",
}

func runFakeReference() error {
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		word, _, _ := strings.Cut(in.Text(), " ")
		if word == "quit" {
			return nil
		}
		if _, err := os.Stdout.WriteString(fakeReferenceAnswers[word]); err != nil {
			return err
		}
	}
	return in.Err()
}

func writeTestFile(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func readTestProbe(t *testing.T, path string) imbalance.File {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := imbalance.Parse(string(text))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestImbalancePositionsTakesHeldOutGamesAndCountsEachImbalance(t *testing.T) {
	out := filepath.Join(t.TempDir(), "probe.txt")
	var summary strings.Builder
	args := []string{"imbalance-positions", "-out", out, labelledGames(t)}
	if err := run(args, &summary, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, p := range readTestProbe(t, out).Positions {
		if p.Source != imbalance.SelfPlaySource {
			t.Errorf("took %+v, not from self-play", p)
		}
	}
	if lines := strings.Count(summary.String(), "\n"); lines != int(netdata.NumImbalances) {
		t.Errorf("the summary has %d lines, want one an imbalance:\n%s", lines, summary.String())
	}
	if err := run(args, io.Discard, io.Discard); err == nil {
		t.Error("imbalance-positions wrote over a file that exists")
	}
}

func TestImbalanceTopUpLabelsPGNPositionsForAShortImbalanceAndReportsTheirSource(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeReferenceEnv, "1")
	pgnDir := filepath.Join(t.TempDir(), "gauntlet")
	if err := os.MkdirAll(filepath.Join(pgnDir, "anchor"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFileAt(t, filepath.Join(pgnDir, "anchor", "games.pgn"), queenVsRooksPGN)
	writeTestFileAt(t, filepath.Join(pgnDir, "notes.txt"), "not a game")
	probe := writeTestFile(t, "labelled.txt", "evaluation "+imbalance.BaselineEvaluation+"\n")
	out := filepath.Join(t.TempDir(), "topped.txt")
	var summary strings.Builder
	args := []string{"imbalance-topup", "-engine", self, "-games", labelledGames(t), "-out", out, "-pgn", pgnDir, probe}
	if err := run(args, &summary, io.Discard); err != nil {
		t.Fatal(err)
	}
	checkToppedUp(t, readTestProbe(t, out), summary.String())
	if err := run(args, io.Discard, io.Discard); err == nil {
		t.Error("imbalance-topup wrote over a file that exists")
	}
}

func checkToppedUp(t *testing.T, f imbalance.File, summary string) {
	t.Helper()
	want := imbalance.Position{Class: netdata.QueenVsTwoRooks, Source: "gauntlet"}
	if len(f.Positions) != 1 || f.Positions[0].Class != want.Class || f.Positions[0].Source != want.Source ||
		f.Positions[0].WDL.Draw != 500 {
		t.Fatalf("topped up %+v, want the PGN game's labelled position", f)
	}
	for _, line := range []string{
		"queen-vs-two-rooks kept-before 0 kept 1 minimum 200 short\n",
		"queen-vs-two-rooks source gauntlet candidates 1 labelled 1 added 1 kept 1\n",
	} {
		if !strings.Contains(summary, line) {
			t.Errorf("the summary lacks %q:\n%s", line, summary)
		}
	}
}

func writeTestFileAt(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
		t.Fatal(err)
	}
}

func TestImbalanceLabelWritesTheReferenceEnginesChancesAndTheBaselinesScore(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeReferenceEnv, "1")
	probe := writeTestFile(t, "probe.txt", "queen-vs-two-rooks\tself-play\t"+queenVsRooksFEN+"\n")
	out := filepath.Join(t.TempDir(), "labelled.txt")
	args := []string{"imbalance-label", "-engine", self, "-out", out, probe}
	if err := run(args, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	f := readTestProbe(t, out)
	p, err := board.ParseFEN(queenVsRooksFEN)
	if err != nil {
		t.Fatal(err)
	}
	if f.Evaluation != imbalance.BaselineEvaluation || len(f.Positions) != 1 {
		t.Fatalf("labelled %+v", f)
	}
	got := f.Positions[0]
	if got.WDL.Win != 250 || got.WDL.Draw != 500 || got.WDL.Loss != 250 || got.Baseline != eval.Evaluate(&p) {
		t.Fatalf("labelled %+v, want the engine's chances and the evaluation's %d", got, eval.Evaluate(&p))
	}
}

func TestImbalanceProbeReadsTheStoredBaselineAndBlocksAnImbalanceShortOfItsMinimum(t *testing.T) {
	probe := writeTestFile(t, "labelled.txt", "evaluation "+imbalance.BaselineEvaluation+"\n"+
		"queen-vs-two-rooks\tself-play\t"+queenVsRooksFEN+"\t250 500 250\t"+storedBaseline+"\n")
	var report strings.Builder
	err := run([]string{"imbalance-probe", "-k", testK, "-net", toyNet, "-scale", toyScale, probe}, &report,
		io.Discard)
	if !errors.Is(err, errImbalanceGate) {
		t.Fatalf("got %v, want %v", err, errImbalanceGate)
	}
	for _, want := range []string{
		"\nnet ", "\nscale 145\n", "K 0.00692\n", "queen-vs-two-rooks all positions 1 baseline-error 0.4998 ",
		"queen-vs-two-rooks minimum 200 gate too-few\n", "gate fail\n",
	} {
		if !strings.Contains(report.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, report.String())
		}
	}
}

func TestTheImbalanceCommandsRefuseBadArguments(t *testing.T) {
	unlabelled := writeTestFile(t, "probe.txt", "queen-vs-two-rooks\tself-play\t"+queenVsRooksFEN+"\n")
	for _, c := range []struct {
		args []string
		want error
	}{
		{[]string{"imbalance-positions", "-out", "x"}, errImbalancePositionsUsage},
		{[]string{"imbalance-topup", "-engine", "e", "-games", "g", "-out", "x", unlabelled}, errImbalanceTopUpUsage},
		{[]string{"imbalance-topup", "-engine", "e", "-out", "x", "-pgn", "d", unlabelled}, errImbalanceTopUpUsage},
		{
			[]string{"imbalance-topup", "-engine", "e", "-games", "g", "-out", "x", "-pgn", "d", unlabelled},
			imbalance.ErrUnlabelled,
		},
		{[]string{"imbalance-label", "-out", "x", unlabelled}, errImbalanceLabelUsage},
		{[]string{"imbalance-label", "-engine", "e", "-out", "x", "-jobs", "0", unlabelled}, errImbalanceLabelUsage},
		{[]string{"imbalance-probe", "-net", toyNet, "-scale", toyScale, unlabelled}, errImbalanceProbeUsage},
		{[]string{"imbalance-probe", "-k", testK, "-net", toyNet, unlabelled}, errImbalanceProbeUsage},
		{
			[]string{"imbalance-probe", "-k", testK, "-net", toyNet, "-scale", toyScale, unlabelled},
			imbalance.ErrUnlabelled,
		},
	} {
		if err := run(c.args, io.Discard, io.Discard); !errors.Is(err, c.want) {
			t.Errorf("%q: %v, want %v", c.args, err, c.want)
		}
	}
}
