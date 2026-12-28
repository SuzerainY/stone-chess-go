package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/relabel"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

const (
	signalsSeed      = "5"
	relabelSoftNodes = "50"
)

type signalsOutput struct {
	head    string
	rows    [][]string
	summary string
}

func depthSignalsOf(games, relabelled, out, oneIn string) error {
	return run([]string{
		"depth-signals", "-seed", signalsSeed, "-one-in", oneIn, "-relabelled", relabelled, "-out", out,
		"-workers", "3", games,
	}, io.Discard, io.Discard)
}

func relabelledRun(t *testing.T, nodes string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "relabelled")
	if err := relabelOf(labelledGames(t), out, nodes, relabelSoftNodes); err != nil {
		t.Fatal(err)
	}
	return out
}

func readSignals(t *testing.T, dir string) signalsOutput {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(string(readBytes(t, filepath.Join(dir, depthSignalsName))), "\n"), "\n")
	if len(lines) < 2 || lines[1] != strings.Join(depthSignalsColumns, "\t") {
		t.Fatalf("the signals start %q, want a head and the columns", lines[:min(len(lines), 2)])
	}
	o := signalsOutput{head: lines[0], summary: string(readBytes(t, filepath.Join(dir, netDataSummaryName)))}
	for _, line := range lines[2:] {
		row := strings.Split(line, "\t")
		if len(row) != len(depthSignalsColumns) {
			t.Fatalf("%q has %d fields, want %d", line, len(row), len(depthSignalsColumns))
		}
		o.rows = append(o.rows, row)
	}
	return o
}

func column(t *testing.T, row []string, name string) int {
	t.Helper()
	for i, c := range depthSignalsColumns {
		if c == name {
			n, err := strconv.Atoi(row[i])
			if err != nil {
				t.Fatalf("%s %q: %v", name, row[i], err)
			}
			return n
		}
	}
	t.Fatalf("no column %s", name)
	return 0
}

func trainBoards(t *testing.T, dir, name string) []netdata.BulletBoard {
	t.Helper()
	data := readBytes(t, filepath.Join(dir, name))
	boards := make([]netdata.BulletBoard, 0, len(data)/netdata.BulletSize)
	for at := 0; at < len(data); at += netdata.BulletSize {
		b, err := netdata.ParseBullet(data[at : at+netdata.BulletSize])
		if err != nil {
			t.Fatal(err)
		}
		boards = append(boards, b)
	}
	return boards
}

func TestDepthSignalsJoinEveryTrainingPositionToTheRelabel(t *testing.T) {
	relabelled := relabelledRun(t, "51")
	out := filepath.Join(t.TempDir(), "signals")
	if err := depthSignalsOf(labelledGames(t), relabelled, out, "1"); err != nil {
		t.Fatal(err)
	}
	o := readSignals(t, out)
	original := trainBoards(t, relabelled, "train"+netDataSuffix)
	deep := trainBoards(t, relabelled, "train"+relabelledSuffix+netDataSuffix)
	if len(o.rows) != len(original) || len(original) == 0 {
		t.Fatalf("%d rows for %d records, want one each", len(o.rows), len(original))
	}
	for i, row := range o.rows {
		if !rowMatches(t, row, i, &original[i], &deep[i]) {
			t.Fatalf("row %d %q does not match record %d: %+v, %+v", i, row, i, original[i], deep[i])
		}
	}
	want := "# depth-signals seed " + signalsSeed + " one-in 1 records " + strconv.Itoa(len(original)) +
		" sampled " + strconv.Itoa(len(original))
	if o.head != want {
		t.Fatalf("head %q, want %q", o.head, want)
	}
	if strings.Contains(o.summary, ", not in the relabel 0\n") {
		t.Fatalf("a hard limit one node above the soft one left nothing out of the relabel:\n%s", o.summary)
	}
}

func rowMatches(t *testing.T, row []string, index int, original, deep *netdata.BulletBoard) bool {
	t.Helper()
	return column(t, row, "index") == index && column(t, row, "score") == int(original.Score) &&
		column(t, row, "nodes") > 0 &&
		column(t, row, "deep-score") == int(deep.Score) && column(t, row, "outcome") == int(original.Outcome)
}

func TestDepthSignalsDrawTheSampleTheirHeadCounts(t *testing.T) {
	relabelled := relabelledRun(t, "200")
	out := filepath.Join(t.TempDir(), "signals")
	if err := depthSignalsOf(labelledGames(t), relabelled, out, "3"); err != nil {
		t.Fatal(err)
	}
	o := readSignals(t, out)
	records := len(trainBoards(t, relabelled, "train"+netDataSuffix))
	seed, err := strconv.ParseUint(signalsSeed, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := relabel.SampleCount(seed, records, 3)
	if !strings.HasSuffix(o.head, " sampled "+strconv.Itoa(want)) || len(o.rows) != want || want == 0 {
		t.Fatalf("head %q and %d rows, want %d sampled", o.head, len(o.rows), want)
	}
	last := -1
	for _, row := range o.rows {
		index := column(t, row, "index")
		if index <= last || !relabel.Sampled(seed, index, 3) {
			t.Fatalf("row %q is out of order or not drawn", row)
		}
		last = index
	}
}

func TestDepthSignalsRefuseARelabelOfOtherPositions(t *testing.T) {
	games := labelledGames(t)
	cases := map[string]struct {
		change func(t *testing.T, dir string)
		want   error
	}{
		"two records swapped": {swapFirstRecords, errNotTheRelabels},
		"a record missing":    {dropFirstRecord, errRelabelCounts},
		"a result changed":    {changeADeepResult, errNotAPair},
	}
	for name, c := range cases {
		relabelled := relabelledRun(t, "200")
		c.change(t, relabelled)
		err := depthSignalsOf(games, relabelled, filepath.Join(t.TempDir(), "signals"), "1")
		if !errors.Is(err, c.want) {
			t.Fatalf("%s: got %v, want %v", name, err, c.want)
		}
	}
}

func rewriteRecords(t *testing.T, path string, change func([]byte) []byte) {
	t.Helper()
	if err := os.WriteFile(path, change(readBytes(t, path)), fileMode); err != nil {
		t.Fatal(err)
	}
}

func bothFiles(dir string) []string {
	return []string{
		filepath.Join(dir, "train"+netDataSuffix), filepath.Join(dir, "train"+relabelledSuffix+netDataSuffix),
	}
}

func swapFirstRecords(t *testing.T, dir string) {
	t.Helper()
	for _, path := range bothFiles(dir) {
		rewriteRecords(t, path, func(data []byte) []byte {
			first := append([]byte(nil), data[:netdata.BulletSize]...)
			copy(data, data[netdata.BulletSize:2*netdata.BulletSize])
			copy(data[netdata.BulletSize:], first)
			return data
		})
	}
}

func dropFirstRecord(t *testing.T, dir string) {
	t.Helper()
	for _, path := range bothFiles(dir) {
		rewriteRecords(t, path, func(data []byte) []byte { return data[netdata.BulletSize:] })
	}
}

func changeADeepResult(t *testing.T, dir string) {
	t.Helper()
	rewriteRecords(t, bothFiles(dir)[1], func(data []byte) []byte {
		b, err := netdata.ParseBullet(data[:netdata.BulletSize])
		if err != nil {
			t.Fatal(err)
		}
		b.Outcome = (b.Outcome + 1) % (netdata.Win + 1)
		return append(b.Append(nil), data[netdata.BulletSize:]...)
	})
}

func TestTheNextLabelIsTheNextPlysAndAGamesLastMoveHasNone(t *testing.T) {
	labels := []selfplay.Label{{Score: 10, Depth: 3}, {Score: -20, Depth: 4, Cut: true}, {Score: 30, Depth: 5}}
	g := selfplay.Game{Labels: labels}
	g.Moves = slices.Grow(g.Moves, 5)[:5]
	for ply, want := range map[int]nextLabel{
		2: {label: labels[1], present: true},
		3: {label: labels[2], present: true},
		4: {},
	} {
		if got := nextLabelOf(&g, ply); got != want {
			t.Fatalf("ply %d: %+v, want %+v", ply, got, want)
		}
	}
}

func TestDepthSignalsRefuseMissingOptions(t *testing.T) {
	for _, args := range [][]string{
		{"depth-signals", "-one-in", "0", "-relabelled", "r", "-out", "o", "g"},
		{"depth-signals", "-one-in", "2", "-out", "o", "g"},
		{"depth-signals", "-one-in", "2", "-relabelled", "r", "g"},
		{"depth-signals", "-one-in", "2", "-relabelled", "r", "-out", "o"},
	} {
		if err := run(args, io.Discard, io.Discard); !errors.Is(err, errDepthSignalsUsage) {
			t.Fatalf("%q: got %v, want %v", args, err, errDepthSignalsUsage)
		}
	}
}
