package gamereview

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	gamesDir    = "testdata/scan"
	wantDir     = "testdata/want"
	privateMark = "Private"
)

var sessionStart = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

var outputFiles = []string{gamesFile, movesFile, flagsFile, summaryFile}

func scanInto(t *testing.T, sel Selection) (string, error) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	_, err := Scan(sel, out)
	return out, err
}

func readOutput(t *testing.T, dir, name string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(text), "\r\n", "\n")
}

func TestScanWritesTheFourTables(t *testing.T) {
	out, err := scanInto(t, Selection{Paths: []string{gamesDir}, Since: sessionStart})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, name := range outputFiles {
		got, want := readOutput(t, out, name), readOutput(t, wantDir, name)
		if got != want {
			t.Errorf("%s differs from %s:\n%s", name, wantDir, firstDifference(got, want))
		}
	}
}

func firstDifference(got, want string) string {
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range max(len(gotLines), len(wantLines)) {
		g, w := lineAt(gotLines, i), lineAt(wantLines, i)
		if g != w {
			return "line " + strconv.Itoa(i+1) + "\n got: " + g + "\nwant: " + w
		}
	}
	return ""
}

func lineAt(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return "<none>"
}

func TestScanLeavesOutGamesBeforeSinceUnreplayed(t *testing.T) {
	_, err := scanInto(t, Selection{Paths: []string{gamesDir}})
	if !errors.Is(err, errNoClock) || strings.Count(err.Error(), "game0000") != 1 {
		t.Errorf("Scan of every game = %v, want game0000's missing clock", err)
	}
}

func TestScanGameSelectsOneGame(t *testing.T) {
	out, err := scanInto(t, Selection{Paths: []string{gamesDir}, Since: sessionStart, Game: "game0002"})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	rows := strings.Split(strings.TrimSpace(readOutput(t, out, gamesFile)), "\n")
	if len(rows) != 2 || !strings.HasPrefix(rows[1], "game0002\t") {
		t.Errorf("games.tsv rows = %q, want the header and game0002", rows)
	}
}

func TestScanReportsSelectionsWithoutGames(t *testing.T) {
	cases := []struct {
		name string
		sel  Selection
		want error
	}{
		{"unknown ID", Selection{Paths: []string{gamesDir}, Since: sessionStart, Game: "nogame00"}, ErrGameMissing},
		{"nothing since", Selection{Paths: []string{gamesDir}, Since: sessionStart.AddDate(1, 0, 0)}, ErrNoGames},
	}
	for _, c := range cases {
		if _, err := scanInto(t, c.sel); !errors.Is(err, c.want) {
			t.Errorf("%s: Scan = %v, want %v", c.name, err, c.want)
		}
	}
}

func copyGame(t *testing.T, dir, id, name string) {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(gamesDir, "PrivateWhiteName vs PrivateBlackName - "+id+".pgn"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, name), string(text))
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestScanRefusesAGameChosenTwice(t *testing.T) {
	dir := t.TempDir()
	copyGame(t, dir, "game0001", "a.pgn")
	copyGame(t, dir, "game0001", "b.pgn")
	if _, err := scanInto(t, Selection{Paths: []string{dir}}); !errors.Is(err, ErrDuplicate) {
		t.Errorf("Scan = %v, want ErrDuplicate", err)
	}
}

func TestScanRefusesAnExistingOutputDirectory(t *testing.T) {
	out := filepath.Join(t.TempDir(), privateMark+"Out")
	if err := os.Mkdir(out, dirPerm); err != nil {
		t.Fatal(err)
	}
	_, err := Scan(Selection{Paths: []string{gamesDir}, Since: sessionStart}, out)
	if !errors.Is(err, os.ErrExist) || strings.Contains(err.Error(), privateMark) {
		t.Errorf("Scan = %v, want os.ErrExist without the path", err)
	}
}

func TestEvalsOnBothSidesAreAnError(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "x.pgn"), `[GameId "both0001"] [UTCDate "2026.12.08"] [UTCTime "10:00:00"]
[TimeControl "180+2"] [Result "*"] [Termination "Unterminated"]
1. e4 { [%clk 0:03:00] } ( 1. e4 { [%eval 0.1,5] } ) 1... e5 { [%clk 0:03:00] } ( 1... e5 { [%eval 0.1,5] } ) *
`)
	if _, err := scanInto(t, Selection{Paths: []string{dir}}); !errors.Is(err, errBothSides) {
		t.Errorf("Scan = %v, want errBothSides", err)
	}
}

func TestOutputsNeverHoldPlayerNames(t *testing.T) {
	out, err := scanInto(t, Selection{Paths: []string{gamesDir}, Since: sessionStart})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, name := range outputFiles {
		if strings.Contains(readOutput(t, out, name), privateMark) {
			t.Errorf("%s holds a player name", name)
		}
	}
}

func TestErrorsNeverHoldPathsOrNames(t *testing.T) {
	dir := filepath.Join(t.TempDir(), privateMark+"Person")
	if err := os.Mkdir(dir, dirPerm); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, privateMark+"A vs "+privateMark+"B - bad00001.pgn"), "1. e4 e5 2. Ke3 *")
	writeFile(t, filepath.Join(dir, privateMark+"C.pgn"), "[GameId \"x\"]\n1. e4 *")
	cases := [][]string{{filepath.Join(dir, "missing")}, {dir}, {filepath.Join(dir, privateMark+"C.pgn")}}
	for _, paths := range cases {
		_, err := scanInto(t, Selection{Paths: paths})
		if err == nil || strings.Contains(err.Error(), privateMark) {
			t.Errorf("Scan(%q) = %v, want an error without the path", paths, err)
		}
	}
}

func TestSinceKeepsAGameStartedAtThatInstant(t *testing.T) {
	first := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	out, err := scanInto(t, Selection{Paths: []string{gamesDir}, Since: first})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if rows := strings.Count(readOutput(t, out, gamesFile), "\n"); rows != 6 {
		t.Errorf("games.tsv has %d lines, want the header and 5 games", rows)
	}
}
