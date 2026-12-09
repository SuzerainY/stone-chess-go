package gamereview

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/uciclient"
)

const batchWantDir = "testdata/batch/want"

var sessionGames = Selection{Paths: []string{gamesDir}, Since: sessionStart}

func batchOK(t *testing.T, run *oracleRun) string {
	t.Helper()
	out, err := batchInto(t, sessionGames, &run.oracle)
	if err != nil {
		t.Fatalf("Batch: %v", err)
	}
	return out
}

func TestBatchWritesTheFourTablesWithTheOracleColumns(t *testing.T) {
	out := batchOK(t, fakeOracleRun(t, fakeNormal, scoresFile, 1))
	for _, name := range outputFiles {
		got, want := readOutput(t, out, name), readOutput(t, batchWantDir, name)
		if got != want {
			t.Errorf("%s differs from %s:\n%s", name, batchWantDir, firstDifference(got, want))
		}
	}
}

func TestBatchOutputDoesNotDependOnJobs(t *testing.T) {
	one := batchOK(t, fakeOracleRun(t, fakeNormal, scoresFile, 1))
	four := batchOK(t, fakeOracleRun(t, fakeNormal, scoresFile, 4))
	for _, name := range outputFiles {
		if got, want := readOutput(t, four, name), readOutput(t, one, name); got != want {
			t.Errorf("%s with 4 jobs differs from 1 job:\n%s", name, firstDifference(got, want))
		}
	}
}

func oracleLog(t *testing.T, run *oracleRun) []string {
	t.Helper()
	return strings.Split(strings.TrimSpace(readOutput(t, filepath.Dir(run.log), filepath.Base(run.log))), "\n")
}

func count(lines []string, want string) int {
	n := 0
	for _, line := range lines {
		if line == want {
			n++
		}
	}
	return n
}

func TestBatchConfiguresOneThreadTheHashAndTheGivenOptions(t *testing.T) {
	run := fakeOracleRun(t, fakeNormal, scoresFile, 1, Option{Name: "SyzygyPath", Value: "/tb"})
	batchOK(t, run)
	lines := oracleLog(t, run)
	for _, want := range []string{
		"setoption name Threads value 1", "setoption name Hash value 256", "setoption name SyzygyPath value /tb",
	} {
		if count(lines, want) != 1 {
			t.Errorf("oracle received %q %d times, want once", want, count(lines, want))
		}
	}
}

func TestBatchStartsEachGameAndEachRecheckFreshAndSendsTheWholeHistory(t *testing.T) {
	run := fakeOracleRun(t, fakeNormal, scoresFile, 1)
	batchOK(t, run)
	lines := oracleLog(t, run)
	if got := count(lines, "ucinewgame"); got != 10 {
		t.Errorf("ucinewgame sent %d times, want once for each of 6 games and 4 rechecks", got)
	}
	history := "position fen k7/8/8/8/8/8/1R6/7K w - - 92 80 moves b2b3 a8a7 b3b2 a7a8 b2b3 a8a7 b3b2"
	if count(lines, history) != 1 {
		t.Errorf("oracle never received game0006's last searched position with its history %q", history)
	}
}

func TestBatchScoresTerminalPositionsByRuleWithoutSearching(t *testing.T) {
	run := fakeOracleRun(t, fakeNormal, scoresFile, 1)
	batchOK(t, run)
	for _, line := range oracleLog(t, run) {
		if strings.HasSuffix(line, "moves c2c1 a1c1") || strings.HasSuffix(line, "b3b2 a7a8 b2b3 a8a7 b3b2 a7a8") {
			t.Errorf("oracle searched a terminal position: %q", line)
		}
	}
}

func scoresWith(t *testing.T, line string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "scores.tsv")
	writeFile(t, path, line+"\n")
	return path
}

func TestBatchFailuresNameTheCauseAndLeaveNoOutput(t *testing.T) {
	start := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq -"
	cases := []struct {
		name   string
		mode   string
		scores string
		want   error
	}{
		{"no Threads option", fakeNoThreads, scoresFile, uciclient.ErrUnknownOption},
		{"no MultiPV option", fakeNoMultiPV, scoresFile, uciclient.ErrUnknownOption},
		{"searchmoves ignored", fakeAnyMove, scoresFile, errOracleMove},
		{"illegal bestmove", fakeNormal, scoresWith(t, start+"\tcp 0\te2e5"), errOracleMove},
		{"no score", fakeNormal, scoresWith(t, start+"\t"+noScore+"\t"), errNoScore},
	}
	for _, c := range cases {
		run := fakeOracleRun(t, c.mode, c.scores, 2)
		out, err := batchInto(t, sessionGames, &run.oracle)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: Batch = %v, want %v", c.name, err, c.want)
		}
		if _, statErr := os.Stat(out); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("%s: output directory left behind: %v", c.name, statErr)
		}
	}
}

func TestBatchNamesAnOptionValueTheOracleDoesNotAdvertise(t *testing.T) {
	run := fakeOracleRun(t, fakeNormal, scoresFile, 1)
	run.oracle.Hash = fakeMaxHash + 1
	out, err := batchInto(t, sessionGames, &run.oracle)
	if !errors.Is(err, uciclient.ErrOptionValue) || !strings.Contains(err.Error(), `"Hash"`) {
		t.Errorf("Batch = %v, want %v naming Hash", err, uciclient.ErrOptionValue)
	}
	if _, statErr := os.Stat(out); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("output directory left behind: %v", statErr)
	}
}

func TestBatchOutputsNeverHoldPlayerOrOracleNames(t *testing.T) {
	out := batchOK(t, fakeOracleRun(t, fakeNormal, scoresFile, 2))
	for _, name := range outputFiles {
		text := readOutput(t, out, name)
		if strings.Contains(text, privateMark) || strings.Contains(text, fakeOracleName) {
			t.Errorf("%s holds a player or oracle name", name)
		}
	}
}

func TestBatchStartsNoMoreOraclesThanGames(t *testing.T) {
	run := fakeOracleRun(t, fakeNormal, scoresFile, 8)
	batchOK(t, run)
	if got := count(oracleLog(t, run), "uci"); got != 6 {
		t.Errorf("%d oracles started for 6 games, want 6", got)
	}
}
