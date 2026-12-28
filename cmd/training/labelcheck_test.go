package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/relabel"
)

type checkRow map[string]string

func labelCheckOf(games, relabelled, out string, choice ...string) error {
	args := append([]string{"label-check", "-relabelled", relabelled, "-out", out, "-workers", "2"}, choice...)
	return run(append(args, games), io.Discard, io.Discard)
}

func indicesFile(t *testing.T, indices ...int) string {
	t.Helper()
	lines := []string{"# picked by a test", "draw\tindex"}
	for i, index := range indices {
		lines = append(lines, strconv.Itoa(i+1)+"\t"+strconv.Itoa(index))
	}
	path := filepath.Join(t.TempDir(), "picks.tsv")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func readChecks(t *testing.T, dir string) []checkRow {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(string(readBytes(t, filepath.Join(dir, labelCheckName))), "\n"), "\n")
	if len(lines) < 2 || !strings.HasPrefix(lines[0], "# label-check relabelled at nodes ") ||
		lines[1] != strings.Join(labelCheckColumns, "\t") {
		t.Fatalf("the checks start %q, want a head and the columns", lines[:min(len(lines), 2)])
	}
	rows := make([]checkRow, 0, len(lines)-2)
	for _, line := range lines[2:] {
		fields := strings.Split(line, "\t")
		if len(fields) != len(labelCheckColumns) {
			t.Fatalf("%q has %d fields, want %d", line, len(fields), len(labelCheckColumns))
		}
		row := checkRow{}
		for i, name := range labelCheckColumns {
			row[name] = fields[i]
		}
		rows = append(rows, row)
	}
	return rows
}

func (r checkRow) int(t *testing.T, name string) int {
	t.Helper()
	n, err := strconv.Atoi(r[name])
	if err != nil {
		t.Fatalf("%s %q: %v", name, r[name], err)
	}
	return n
}

var sideOutcomes = map[[2]string]netdata.Outcome{
	{"w", "1-0"}: netdata.Win, {"w", "0-1"}: netdata.Loss, {"w", "1/2-1/2"}: netdata.Draw,
	{"b", "1-0"}: netdata.Loss, {"b", "0-1"}: netdata.Win, {"b", "1/2-1/2"}: netdata.Draw,
}

func checkMatchesRecords(t *testing.T, row checkRow, original, deep *netdata.BulletBoard) {
	t.Helper()
	p, err := board.ParseFEN(row["fen"])
	if err != nil {
		t.Fatalf("%v: %v", row, err)
	}
	outcome, known := sideOutcomes[[2]string{row["side"], row["result"]}]
	if row.int(t, "score") != int(original.Score) || row.int(t, "deep-score") != int(deep.Score) ||
		p.Side().String() != row["side"] || !known || outcome != original.Outcome ||
		row.int(t, "nodes") == 0 || row.int(t, "deep-nodes") == 0 || row.int(t, "deep-depth") == 0 {
		t.Fatalf("%v does not match its records %+v and %+v", row, *original, *deep)
	}
}

func TestLabelCheckSearchesTheIndicesAskedForAndReproducesTheirDeepScores(t *testing.T) {
	relabelled := relabelledRun(t, "200")
	original := trainBoards(t, relabelled, "train"+netDataSuffix)
	deep := trainBoards(t, relabelled, "train"+relabelledSuffix+netDataSuffix)
	asked := []int{len(original) - 1, 0, 2}
	out := filepath.Join(t.TempDir(), "checks")
	if err := labelCheckOf(labelledGames(t), relabelled, out, "-indices", indicesFile(t, asked...)); err != nil {
		t.Fatal(err)
	}
	rows := readChecks(t, out)
	want := []int{0, 2, len(original) - 1}
	if len(rows) != len(want) {
		t.Fatalf("%d rows, want %d", len(rows), len(want))
	}
	for i, row := range rows {
		index := row.int(t, "index")
		if index != want[i] {
			t.Fatalf("row %d is record %d, want %d", i, index, want[i])
		}
		checkMatchesRecords(t, row, &original[index], &deep[index])
	}
	summary := string(readBytes(t, filepath.Join(out, netDataSummaryName)))
	if !strings.Contains(summary, "checked 3, every deep score reproduced\n") {
		t.Fatalf("summary:\n%s", summary)
	}
}

func TestLabelCheckWithoutIndicesChecksTheRecordsTheSeedDraws(t *testing.T) {
	relabelled := relabelledRun(t, "200")
	records := len(trainBoards(t, relabelled, "train"+netDataSuffix))
	out := filepath.Join(t.TempDir(), "checks")
	if err := labelCheckOf(labelledGames(t), relabelled, out, "-seed", "5", "-one-in", "3"); err != nil {
		t.Fatal(err)
	}
	rows := readChecks(t, out)
	if want := relabel.SampleCount(5, records, 3); len(rows) != want || want == 0 {
		t.Fatalf("%d rows, want %d", len(rows), want)
	}
	for _, row := range rows {
		if !relabel.Sampled(5, row.int(t, "index"), 3) {
			t.Fatalf("record %s was not drawn", row["index"])
		}
	}
}

func changeTheFirstDeepScore(t *testing.T, dir string) {
	t.Helper()
	rewriteRecords(t, bothFiles(dir)[1], func(data []byte) []byte {
		b, err := netdata.ParseBullet(data[:netdata.BulletSize])
		if err != nil {
			t.Fatal(err)
		}
		b.Score++
		return append(b.Append(nil), data[netdata.BulletSize:]...)
	})
}

func renameTheGamesInTheSummary(t *testing.T, dir string) {
	t.Helper()
	rewriteRecords(t, filepath.Join(dir, netDataSummaryName), func(data []byte) []byte {
		return append([]byte("other "), data...)
	})
}

func TestLabelCheckRefusesWhatItCannotReproduceOrFind(t *testing.T) {
	games := labelledGames(t)
	cases := map[string]struct {
		change  func(t *testing.T, dir string)
		indices []int
		want    error
	}{
		"a deep score changed":           {changeTheFirstDeepScore, []int{0}, errDeepNotReproduced},
		"the summary names other games":  {renameTheGamesInTheSummary, []int{0}, errNotThisRelabel},
		"an index past the training set": {func(*testing.T, string) {}, []int{0, 1 << 30}, errIndicesMissing},
	}
	for name, c := range cases {
		relabelled := relabelledRun(t, "200")
		c.change(t, relabelled)
		err := labelCheckOf(games, relabelled, filepath.Join(t.TempDir(), "checks"), "-indices",
			indicesFile(t, c.indices...))
		if !errors.Is(err, c.want) {
			t.Fatalf("%s: got %v, want %v", name, err, c.want)
		}
	}
}

func TestLabelCheckRefusesAnIndicesFileWithoutAnIndexColumnOrANumber(t *testing.T) {
	for name, content := range map[string]string{
		"no index column": "draw\tgame\n1\t2\n",
		"a word as index": "index\n12\nseven\n",
		"a short line":    "draw\tindex\n1\n",
		"nothing":         "# only a comment\n",
	} {
		path := filepath.Join(t.TempDir(), "picks.tsv")
		if err := os.WriteFile(path, []byte(content), fileMode); err != nil {
			t.Fatal(err)
		}
		if _, err := readIndices(path); !errors.Is(err, errNoIndexColumn) {
			t.Fatalf("%s: got %v, want %v", name, err, errNoIndexColumn)
		}
	}
}

func TestLabelCheckRefusesMissingOrDoubleChoices(t *testing.T) {
	for _, args := range [][]string{
		{"label-check", "-relabelled", "r", "-out", "o", "g"},
		{"label-check", "-relabelled", "r", "-out", "o", "-indices", "i", "-one-in", "3", "g"},
		{"label-check", "-out", "o", "-indices", "i", "g"},
		{"label-check", "-relabelled", "r", "-indices", "i", "g"},
		{"label-check", "-relabelled", "r", "-out", "o", "-indices", "i"},
		{"label-check", "-relabelled", "r", "-out", "o", "-one-in", "-2", "g"},
	} {
		if err := run(args, io.Discard, io.Discard); !errors.Is(err, errLabelCheckUsage) {
			t.Fatalf("%q: got %v, want %v", args, err, errLabelCheckUsage)
		}
	}
}
