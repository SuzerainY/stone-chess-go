package gamereview

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

const (
	matchGames   = "testdata/match/games.pgn"
	matchScores  = "testdata/match/scores.tsv"
	matchWantDir = "testdata/match/want"
	firstGame    = "position fen rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1 moves e2e4"
	firstBook    = " e7e5 g1f3 b8c6"
)

var matchOutputs = []string{gamesFile, movesFile, summaryFile}

func matchInto(t *testing.T, paths []string, o *Oracle) (string, error) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	_, err := Match(context.Background(), paths, o, out)
	return out, err
}

func matchOK(t *testing.T, run *oracleRun) string {
	t.Helper()
	out, err := matchInto(t, []string{matchGames}, &run.oracle)
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	return out
}

func TestMatchWritesGamesMovesAndTheErrorProfile(t *testing.T) {
	out := matchOK(t, fakeOracleRun(t, fakeNormal, matchScores, 1))
	for _, name := range matchOutputs {
		if got, want := readOutput(t, out, name), readOutput(t, matchWantDir, name); got != want {
			t.Errorf("%s differs from %s:\n%s", name, matchWantDir, firstDifference(got, want))
		}
	}
}

func TestMatchOutputDoesNotDependOnJobs(t *testing.T) {
	one := matchOK(t, fakeOracleRun(t, fakeNormal, matchScores, 1))
	two := matchOK(t, fakeOracleRun(t, fakeNormal, matchScores, 2))
	for _, name := range matchOutputs {
		if got, want := readOutput(t, two, name), readOutput(t, one, name); got != want {
			t.Errorf("%s with 2 jobs differs from 1 job:\n%s", name, firstDifference(got, want))
		}
	}
}

func TestMatchSearchesNoBookPositionButSendsTheBookAsHistory(t *testing.T) {
	run := fakeOracleRun(t, fakeNormal, matchScores, 1)
	out := matchOK(t, run)
	lines := oracleLog(t, run)
	if count(lines, firstGame+firstBook) != 1 {
		t.Errorf("oracle never searched the first position after the book with its history %q", firstBook)
	}
	for _, line := range lines {
		rest, ok := strings.CutPrefix(line, firstGame)
		if ok && len(strings.Fields(rest)) < len(strings.Fields(firstBook)) {
			t.Errorf("oracle searched a book position: %q", line)
		}
	}
	if moves := readOutput(t, out, movesFile); strings.Contains(moves, "\te2e4\t") {
		t.Errorf("%s has a row for a book move", movesFile)
	}
}

func TestMatchTakesEachPlayerFromTheWhiteAndBlackTags(t *testing.T) {
	moves := readOutput(t, matchOK(t, fakeOracleRun(t, fakeNormal, matchScores, 1)), movesFile)
	for _, want := range []string{
		"1.1\t5\t3\tw\tnew\t", "1.1\t6\t3\tb\tbase\t", "1.2\t3\t2\tw\tbase\t",
		"1.2\t4\t2\tb\tnew\t",
	} {
		if !strings.Contains(moves, want) {
			t.Errorf("%s has no row starting %q", movesFile, want)
		}
	}
}

func TestMatchProfilesOnlyMovesFromWithin400(t *testing.T) {
	summary := readOutput(t, matchOK(t, fakeOracleRun(t, fakeNormal, matchScores, 1)), summaryFile)
	for _, want := range []string{
		"profile\tnew\treviewed_moves\t7", "profile\tnew\tmoves\t5", "profile\tnew\tblunders\t1",
		"profile\tnew\tmistakes\t1", "profile\tbase\treviewed_moves\t7", "profile\tbase\tmoves\t5",
		"profile\tbase\tblunders\t0", "profile\tbase\tinaccuracies\t1",
	} {
		if !strings.Contains(summary, want+"\n") {
			t.Errorf("%s has no row %q", summaryFile, want)
		}
	}
}

func TestMatchOutputsNeverHoldTheOracleNameOrAPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "SecretFile.pgn")
	writeFile(t, path, readOutput(t, filepath.Dir(matchGames), filepath.Base(matchGames)))
	run := fakeOracleRun(t, fakeNormal, matchScores, 1)
	out, err := matchInto(t, []string{path}, &run.oracle)
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	for _, name := range matchOutputs {
		text := readOutput(t, out, name)
		if strings.Contains(text, fakeOracleName) || strings.Contains(text, "SecretFile") {
			t.Errorf("%s holds the oracle's name or an input path", name)
		}
	}
}

const matchGameText = `[White "new"]
[Black "base"]
[Result "*"]

1. e4 {book} e5 {book} 2. Nf3 Nc6 *
`

func TestMatchRejectsGamesItCannotAttribute(t *testing.T) {
	cases := []struct {
		name string
		text string
		want error
	}{
		{"no White tag", strings.Replace(matchGameText, `[White "new"]`, "", 1), errMissingTag},
		{"no Result tag", strings.Replace(matchGameText, `[Result "*"]`, "", 1), errMissingTag},
		{"empty White", strings.Replace(matchGameText, `"new"`, `""`, 1), errPlayers},
		{"one name for both", strings.Replace(matchGameText, `"base"`, `"new"`, 1), errPlayers},
		{"unknown result", strings.Replace(matchGameText, `[Result "*"]`, `[Result "1-1"]`, 1), errResult},
		{"book after the book", strings.Replace(matchGameText, "Nc6", "Nc6 {book}", 1), errLateBook},
		{"no games", "", ErrNoGames},
	}
	for _, c := range cases {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "match.pgn"), c.text)
		run := fakeOracleRun(t, fakeNormal, matchScores, 1)
		out, err := matchInto(t, []string{dir}, &run.oracle)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: Match = %v, want %v", c.name, err, c.want)
		}
		if _, statErr := os.Stat(out); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("%s: output directory made: %v", c.name, statErr)
		}
	}
}

func TestMatchNamesTheGameByFileAndPosition(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.pgn"), matchGameText)
	writeFile(t, filepath.Join(dir, "b.pgn"), matchGameText+"\n"+strings.Replace(matchGameText, "base", "new", 1))
	run := fakeOracleRun(t, fakeNormal, matchScores, 1)
	if _, err := matchInto(t, []string{dir}, &run.oracle); !errors.Is(err, errPlayers) ||
		!strings.Contains(err.Error(), "game 2.2:") {
		t.Errorf("Match = %v, want %v naming game 2.2", err, errPlayers)
	}
}

func TestBookPliesCountsTheLeadingBookMoves(t *testing.T) {
	games := parseText(t, matchGameText)
	if got, err := bookPlies(games[0].Plies); got != 2 || err != nil {
		t.Errorf("bookPlies = %d, %v; want 2, nil", got, err)
	}
	allBook := parseText(t, strings.Replace(matchGameText, "Nf3 Nc6", "Nf3 {book} Nc6 {book}", 1))
	if got, err := bookPlies(allBook[0].Plies); got != 4 || err != nil {
		t.Errorf("bookPlies of an all-book game = %d, %v; want 4, nil", got, err)
	}
}

func parseText(t *testing.T, text string) []notation.Game {
	t.Helper()
	games, err := notation.ParseGames(text)
	if err != nil {
		t.Fatal(err)
	}
	return games
}

func recheckOf(before, played int, capped bool) lossRecheck {
	best, move := oracleLine{score: centipawnScore(before)}, oracleLine{score: centipawnScore(played)}
	s := swing{before: best.score, after: move.score}
	return lossRecheck{lines: []oracleLine{best}, played: move, decided: s.decided(), capped: capped}
}

func TestJudgedCPLossTakesAnUncappedRecheckEitherWayAndKeepsThePassWhenCapped(t *testing.T) {
	cases := []struct {
		name    string
		recheck *lossRecheck
		want    int
	}{
		{"no recheck keeps the pass", nil, 150},
		{"recheck raises", new(recheckOf(100, -150, false)), 250},
		{"recheck lowers", new(recheckOf(100, 40, false)), 60},
		{"capped recheck never raises", new(recheckOf(100, -150, true)), 150},
		{"capped recheck never lowers", new(recheckOf(100, 40, true)), 150},
		{"decided recheck counts nothing", new(recheckOf(900, 500, false)), 0},
		{"decided capped recheck keeps the pass", new(recheckOf(900, 500, true)), 150},
	}
	for _, c := range cases {
		r := review{oracle: []oracleEval{{score: centipawnScore(50)}, {score: centipawnScore(100)}}}
		r.lossRechecks = map[int]lossRecheck{}
		if c.recheck != nil {
			r.lossRechecks[1] = *c.recheck
		}
		if got := judgedCPLoss(&r, &move{number: 1}); got != c.want {
			t.Errorf("%s: judgedCPLoss = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestErrorRankSplitsAt50And100And200(t *testing.T) {
	for loss, want := range map[int]string{
		0: unclassified, 49: unclassified, 50: "inaccuracy", 99: "inaccuracy", 100: "mistake", 199: "mistake",
		200: "blunder", 1000: "blunder",
	} {
		if got := errorClasses[errorRank(loss)].name; got != want {
			t.Errorf("class of %d cp = %q, want %q", loss, got, want)
		}
	}
}
