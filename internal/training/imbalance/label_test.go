package imbalance

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	fakeModeEnv   = "IMBALANCE_FAKE_ENGINE"
	fakeLogEnv    = "IMBALANCE_FAKE_LOG"
	fakeWithWDL   = "wdl"
	fakeWithout   = "no-wdl"
	fakeWDL       = "300 500 200"
	labelNodes    = 1000000
	labelJobs     = 2
	labelledCount = 5
	baselineScore = -73
)

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeModeEnv); mode != "" {
		if err := runFakeEngine(mode, os.Getenv(fakeLogEnv)); err != nil {
			fmt.Fprintln(os.Stderr, "fake engine:", err)
		}
		return
	}
	m.Run()
}

func runFakeEngine(mode, logPath string) error {
	log, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		line := in.Text()
		if _, err := fmt.Fprintln(log, line); err != nil {
			return errors.Join(err, log.Close())
		}
		if line == "quit" {
			break
		}
		if _, err := os.Stdout.WriteString(fakeAnswer(mode, line)); err != nil {
			return errors.Join(err, log.Close())
		}
	}
	return errors.Join(in.Err(), log.Close())
}

func fakeAnswer(mode, line string) string {
	word, _, _ := strings.Cut(line, " ")
	wdl := map[string]string{fakeWithWDL: " wdl " + fakeWDL, fakeWithout: ""}[mode]
	return map[string]string{
		"uci": "id name fake\noption name Threads type spin default 1 min 1 max 512\n" +
			"option name UCI_ShowWDL type check default false\nuciok\n",
		"isready": "readyok\n",
		"go":      "info depth 1 score cp 10" + wdl + " pv e2e4\nbestmove e2e4\n",
	}[word]
}

func fakeLabeller(t *testing.T, mode string) (*Labeller, string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(t.TempDir(), "commands.txt")
	t.Setenv(fakeModeEnv, mode)
	t.Setenv(fakeLogEnv, logPath)
	return &Labeller{Path: self, Nodes: labelNodes, Jobs: labelJobs}, logPath
}

func unlabelled(count int) File {
	positions := make([]Position, count)
	for i := range positions {
		positions[i] = Position{Class: netdata.QueenVsTwoRooks, Source: SelfPlaySource, FEN: queenVsTwoRooksFEN}
	}
	return File{Positions: positions}
}

func TestTheLabellerRefusesAnyEvaluationButTheBaselinesAndALabelledFile(t *testing.T) {
	l, logPath := fakeLabeller(t, fakeWithWDL)
	f := unlabelled(1)
	if err := l.Label(context.Background(), &f, "another", constant(0)); !errors.Is(err, ErrNotBaseline) {
		t.Fatalf("another evaluation gave %v, want %v", err, ErrNotBaseline)
	}
	f.Evaluation = BaselineEvaluation
	if err := l.Label(context.Background(), &f, BaselineEvaluation, constant(0)); !errors.Is(err, ErrLabelled) {
		t.Fatalf("a labelled file gave %v, want %v", err, ErrLabelled)
	}
	if _, err := os.Stat(logPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a refused file still started the engine: %v", err)
	}
}

func TestTheLabellerSearchesEachPositionAfreshOnOneThreadWithChancesShown(t *testing.T) {
	l, logPath := fakeLabeller(t, fakeWithWDL)
	f := unlabelled(labelledCount)
	if err := l.Label(context.Background(), &f, BaselineEvaluation, constant(baselineScore)); err != nil {
		t.Fatal(err)
	}
	if f.Evaluation != BaselineEvaluation {
		t.Fatalf("the labelled file names evaluation %q, want the baseline's", f.Evaluation)
	}
	for _, p := range f.Positions {
		if p.WDL != (uciclient.WDL{Win: 300, Draw: 500, Loss: 200}) || p.Baseline != baselineScore {
			t.Fatalf("labelled %+v, want the engine's %s and the baseline's %d", p, fakeWDL, baselineScore)
		}
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(log)
	for command, want := range map[string]int{
		"setoption name Threads value 1":        labelJobs,
		"setoption name UCI_ShowWDL value true": labelJobs,
		"ucinewgame":                            labelledCount,
		"position fen " + queenVsTwoRooksFEN:    labelledCount,
		fmt.Sprintf("go nodes %d", labelNodes):  labelledCount,
	} {
		if got := strings.Count(text, command+"\n"); got != want {
			t.Errorf("sent %q %d times, want %d", command, got, want)
		}
	}
}

func TestTheLabellerRefusesAnEngineThatShowsNoChances(t *testing.T) {
	l, _ := fakeLabeller(t, fakeWithout)
	f := unlabelled(1)
	if err := l.Label(context.Background(), &f, BaselineEvaluation, constant(0)); !errors.Is(err, ErrNoWDL) {
		t.Fatalf("got %v, want %v", err, ErrNoWDL)
	}
}

func TestAValidChanceTripleSumsToAThousand(t *testing.T) {
	for _, c := range []struct {
		wdl  uciclient.WDL
		want bool
	}{
		{uciclient.WDL{Win: 1000}, true},
		{uciclient.WDL{Win: 300, Draw: 500, Loss: 200}, true},
		{uciclient.WDL{Win: 300, Draw: 500, Loss: 199}, false},
		{uciclient.WDL{Win: 1001, Draw: -1}, false},
	} {
		if got := validWDL(c.wdl); got != c.want {
			t.Errorf("%+v: %v, want %v", c.wdl, got, c.want)
		}
	}
}
