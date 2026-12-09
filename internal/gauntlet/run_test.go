package gauntlet

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type murphyAnchor struct {
	name   string
	rating string
	margin string
	counts penta
}

var murphyAnchors = []murphyAnchor{
	{"Rustic Alpha 2", "1720", "20", penta{10, 22, 70, 60, 38}},
	{"Rustic Alpha 3.0.0", "1793", "16", penta{14, 30, 76, 50, 30}},
	{"Halogen 3.0", "1991", "19", penta{48, 62, 60, 22, 8}},
	{"MinimalChess 0.5", "2212", "18", penta{110, 56, 28, 5, 1}},
}

const identity = "stone abc123def456 bench 13333455\n"

func murphyRoster(t *testing.T) string {
	t.Helper()
	rows := []string{row("Stone", "", "", "", "")}
	for _, a := range murphyAnchors {
		rows = append(rows, row(a.name, a.rating, a.margin, sumA, absolute(t, "/gauntlet/"+Slug(a.name)+".exe")))
	}
	return writeRoster(t, rosterText(rows...))
}

func murphyBlocks() []fakeBlock {
	blocks := make([]fakeBlock, len(murphyAnchors))
	for i, a := range murphyAnchors {
		blocks[i] = fakeBlock{slug: Slug(a.name), identity: identity, events: validStream(a.name, a.counts)}
	}
	return blocks
}

func estimated(t *testing.T, blocks []fakeBlock) (Report, string) {
	t.Helper()
	report, err := Estimate(murphyRoster(t), writeRun(t, blocks...))
	if err != nil {
		t.Fatalf("Estimate: %v", err)
	}
	var out strings.Builder
	if err := report.Write(&out); err != nil {
		t.Fatal(err)
	}
	return report, out.String()
}

func TestEstimateReadsEveryBlockAndPrintsMurphysWorkedVector(t *testing.T) {
	report, out := estimated(t, murphyBlocks())
	want := "CCRL Blitz estimate: 1854.0 ± 18.7 (95%, games and anchors), ± 16.1 (95%, games only)," +
		" 1600 games against 4 anchors"
	if !report.Valid() || report.Estimate != want || !strings.HasSuffix(out, "\n"+passLine+"\n") {
		t.Errorf("Estimate printed\n%s\nwant a valid report with %q", out, want)
	}
	squeezed := strings.Join(strings.Fields(report.Table), " ")
	for _, row := range []string{
		"Rustic Alpha 2 1720 20 200 61.8% 55.5% 68.4% 1803 0.279 -3.49",
		"MinimalChess 0.5 2212 18 200 16.4% 29.2% 11.3% 1929 0.130 +3.39",
	} {
		if !strings.Contains(squeezed, row) {
			t.Errorf("table\n%s\nwant the row %q", report.Table, row)
		}
	}
}

func reviewed(report *Report, prefix string) bool {
	return slices.ContainsFunc(report.Reviews, func(s string) bool { return strings.HasPrefix(s, prefix) })
}

func TestEstimateAsksForAReviewOfAPoorFitOrAnOddDrawRate(t *testing.T) {
	report, _ := estimated(t, murphyBlocks())
	if !reviewed(&report, "Rustic Alpha 2: z = -") {
		t.Errorf("reviews %q, want Rustic Alpha 2's z flagged", report.Reviews)
	}
	blocks := murphyBlocks()
	blocks[3].events = validStream("MinimalChess 0.5", penta{150, 0, 0, 0, 50})
	report, _ = estimated(t, blocks)
	if !reviewed(&report, "MinimalChess 0.5: draw rate 0.0%") || !report.Valid() {
		t.Errorf("reviews %q, problems %q; want the draw rate flagged in a valid run", report.Reviews, report.Problems)
	}
}

func TestEstimateRefusesBlocksThatDoNotMix(t *testing.T) {
	cases := map[string]func(b []fakeBlock){
		"identity.txt differs":    func(b []fakeBlock) { b[2].identity = "stone 0000 bench 1\n" },
		"a new fastchess version": func(b []fakeBlock) { b[1].events.version = "fastchess 1.9.0" },
		"round 7 opens differently": func(b []fakeBlock) {
			b[3].events.games[12].opening = []string{"h2h4"}
			b[3].events.games[13].opening = []string{"h2h4"}
		},
		"block halogen-3-0 was not played": func(b []fakeBlock) { b[2].slug = "elsewhere" },
		"block rustic-alpha-2: 2 of 400 games finished": func(b []fakeBlock) {
			b[0].events.games = b[0].events.games[:2]
			b[0].events.extra = 398
		},
	}
	for want, spoil := range cases {
		blocks := murphyBlocks()
		spoil(blocks)
		report, out := estimated(t, blocks)
		if report.Valid() || !strings.Contains(out, failLine+" ") || !strings.Contains(out, want) ||
			!strings.HasSuffix(out, "\n"+failLine+"\n") {
			t.Errorf("printed\n%s\nwant a FAIL containing %q", out, want)
		}
	}
}

func TestEstimateListsAnchorFaultsAndKeepsTheirScore(t *testing.T) {
	blocks := murphyBlocks()
	g := &blocks[2].events.games[0]
	g.termination, g.reason = "time_forfeit", "Black loses on time"
	g.result = "1-0"
	report, _ := estimated(t, blocks)
	if !report.Valid() || len(report.Faults) != 1 ||
		!strings.HasPrefix(report.Faults[0], "anchor fault in block halogen-3-0, game 1 (round 1)") {
		t.Errorf("faults %q, problems %q; want one listed anchor fault and a valid run", report.Faults, report.Problems)
	}
}

func TestEstimatePointsAtEachStoneFaultWithItsLogLines(t *testing.T) {
	blocks := murphyBlocks()
	g := &blocks[1].events.games[1]
	g.result, g.termination, g.reason = "1-0", "time_forfeit", "Black loses on time"
	blocks[1].log = "[Warn] Engine Rustic Alpha 3.0.0 started\r\n[Warn] Engine Stone loses on time by 12ms\n"
	report, out := estimated(t, blocks)
	wantFault := "FAIL block rustic-alpha-3-0-0: Stone fault in game 2 (round 1), Rustic Alpha 3.0.0 vs Stone"
	wantLog := "log rustic-alpha-3-0-0: [Warn] Engine Stone loses on time by 12ms"
	if report.Valid() || !strings.Contains(out, wantFault) || !strings.Contains(out, wantLog+"\n") ||
		strings.Contains(out, "started") {
		t.Errorf("printed\n%s\nwant %q and only the log line naming Stone, %q", out, wantFault, wantLog)
	}
}

func TestEstimateWithNoValidBlockSaysThereIsNoEstimate(t *testing.T) {
	blocks := murphyBlocks()
	for i := range blocks {
		blocks[i].events.ending = "interrupted"
	}
	report, _ := estimated(t, blocks)
	if report.Valid() || !strings.HasPrefix(report.Estimate, "no estimate: ") {
		t.Errorf("estimate %q, want no estimate", report.Estimate)
	}
}

func TestEstimateRefusesUnreadableInput(t *testing.T) {
	blocks := murphyBlocks()
	run := writeRun(t, blocks...)
	if err := os.WriteFile(filepath.Join(run, blocks[0].slug, EventsFile), []byte("{\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Estimate(murphyRoster(t), run); !errors.Is(err, errEvents) {
		t.Errorf("Estimate with broken events = %v, want errEvents", err)
	}
	if _, err := Estimate(filepath.Join(t.TempDir(), "none.tsv"), run); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Estimate without an engine list = %v, want ErrNotExist", err)
	}
}
