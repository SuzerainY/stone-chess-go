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
		" 1600 games against 4 anchors\n" +
		"played anchors rated 100 to 350 from the estimate: 1 above, 1 below; both sides are short of 2\n" +
		"scale fit (diagnostic): s = 0.751, R = 1842.6; R minus the estimate, -11.4, is part of the systematic" +
		" error, not a correction"
	if !report.Valid() || report.Estimate != want || len(report.Reviews) != 0 ||
		!strings.HasSuffix(out, "\n"+passLine+"\n") {
		t.Errorf("Estimate printed\n%s\nwant a valid report with no REVIEW and %q", out, want)
	}
	squeezed := strings.Join(strings.Fields(report.Table), " ")
	for _, row := range []string{
		"anchor ccrl ± pairs score draws expected performance weight z scale z",
		"Rustic Alpha 2 1720 20 200 61.8% 20.5% 68.4% 1803 0.279 -3.49 -0.64",
		"Rustic Alpha 3.0.0 1793 16 200 56.5% 20.0% 58.7% 1838 0.313 -1.12 +0.59",
		"Halogen 3.0 1991 19 200 35.0% 21.0% 31.2% 1883 0.278 +1.95 +0.27",
		"MinimalChess 0.5 2212 18 200 16.4% 15.2% 11.3% 1929 0.130 +3.39 -0.30",
	} {
		if !strings.Contains(squeezed, row) {
			t.Errorf("table\n%s\nwant the row %q", report.Table, row)
		}
	}
}

func reviewed(report *Report, prefix string) bool {
	return slices.ContainsFunc(report.Reviews, func(s string) bool { return strings.HasPrefix(s, prefix) })
}

func TestEstimateAsksForAReviewOfAnAnchorOffTheScaleFitOrAnOddDrawRate(t *testing.T) {
	blocks := murphyBlocks()
	blocks[2].events = validStream("Halogen 3.0", penta{30, 50, 70, 35, 15})
	report, _ := estimated(t, blocks)
	if len(report.Reviews) != 1 || !reviewed(&report, "Halogen 3.0: scale-fit z = +3.35") || !report.Valid() {
		t.Errorf("reviews %q, problems %q; want only Halogen 3.0's z flagged in a valid run", report.Reviews,
			report.Problems)
	}
	blocks = murphyBlocks()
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
		"block rustic-alpha-3-0-0 plans 250 games and block rustic-alpha-2 plans 400": func(b []fakeBlock) {
			b[1].events = validStream("Rustic Alpha 3.0.0", penta{9, 19, 47, 31, 19})
		},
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

func TestEstimateListsAnchorFaultsKeepsTheirScoreAndAsksForAReview(t *testing.T) {
	blocks := murphyBlocks()
	flagged := &blocks[1].events.games[0]
	flagged.result, flagged.termination, flagged.reason = "1-0", "time_forfeit", "Black loses on time"
	blocks[1].log = "[Warn] Engine Rustic Alpha 3.0.0 loses on time against Stone\n"
	stalled := &blocks[2].events.games[2]
	stalled.result, stalled.termination, stalled.reason = "1/2-1/2", "disconnect", "White disconnects"
	blocks[2].faults = faultsHeader + "\n3\tanchor\tHalogen 3.0 crashed; its stderr shows the fault\n"
	report, out := estimated(t, blocks)
	want := []string{
		"anchor fault in block rustic-alpha-3-0-0, game 1 (round 1), Stone vs Rustic Alpha 3.0.0 from ",
		"; " + chargedByFastchess + "; the score stands\n",
		"log rustic-alpha-3-0-0: [Warn] Engine Rustic Alpha 3.0.0 loses on time against Stone\n",
		"anchor fault in block halogen-3-0, game 3 (round 2), Stone vs Halogen 3.0 from ",
		"; recorded in faults.tsv line 2: Halogen 3.0 crashed; its stderr shows the fault; the score stands\n",
		"REVIEW block rustic-alpha-3-0-0: anchor faults: 1; check each against the log lines before publishing\n",
		"REVIEW block halogen-3-0: anchor faults: 1; check each against the log lines before publishing\n",
	}
	for _, w := range want {
		if !report.Valid() || !strings.Contains(out, w) {
			t.Errorf("printed\n%s\nwant a valid run containing %q", out, w)
		}
	}
}

func TestEstimateFailsABlockWithAFaultRecordedOutsideStone(t *testing.T) {
	blocks := murphyBlocks()
	g := &blocks[0].events.games[5]
	g.result, g.termination, g.reason = "1/2-1/2", "disconnect", "Stone disconnects"
	blocks[0].faults = faultsHeader + "\n6\texternal\tWindows Update restarted the machine\n"
	report, out := estimated(t, blocks)
	want := "FAIL block rustic-alpha-2: fault outside Stone in game 6 (round 3)"
	if report.Valid() || !strings.Contains(out, want) || !strings.Contains(out, "; replay only this block\n") {
		t.Errorf("printed\n%s\nwant %q asking to replay only the block", out, want)
	}
}

func TestEstimateRefusesABadFaultsFile(t *testing.T) {
	blocks := murphyBlocks()
	blocks[1].faults = faultsHeader + "\n3\tstone\tStone crashed\n"
	if _, err := Estimate(murphyRoster(t), writeRun(t, blocks...)); !errors.Is(err, errCause) ||
		!strings.Contains(err.Error(), "block rustic-alpha-3-0-0") {
		t.Errorf("Estimate = %v, want errCause naming the block", err)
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

func TestEstimateAcceptsRoutineBlocksOf125Pairs(t *testing.T) {
	routine := []penta{{6, 14, 44, 37, 24}, {9, 19, 47, 31, 19}, {30, 39, 37, 14, 5}, {69, 35, 17, 3, 1}}
	blocks := murphyBlocks()
	for i, a := range murphyAnchors {
		blocks[i].events = validStream(a.name, routine[i])
	}
	report, out := estimated(t, blocks)
	if !report.Valid() || !strings.Contains(report.Estimate, ", 1000 games against 4 anchors\n") {
		t.Errorf("printed\n%s\nwant a valid estimate from 1000 games", out)
	}
}

func TestEstimateIsWithheldUntilEveryBlockIsValid(t *testing.T) {
	cases := map[string]func(b []fakeBlock){
		"a block not yet played": func(b []fakeBlock) { b[3].slug = "elsewhere" },
		"an interrupted block":   func(b []fakeBlock) { b[0].events.ending = "interrupted" },
		"a Stone fault": func(b []fakeBlock) {
			b[2].events.games[0].result, b[2].events.games[0].termination = "0-1", "stall"
		},
	}
	for name, spoil := range cases {
		blocks := murphyBlocks()
		spoil(blocks)
		report, out := estimated(t, blocks)
		if report.Valid() || report.Estimate != withheldEstimate || report.Table != "" ||
			strings.Contains(out, "scale fit") || strings.Contains(out, "%") {
			t.Errorf("%s: printed\n%s\nwant only %q and the FAIL lines", name, out, withheldEstimate)
		}
	}
}

func TestEstimateOfAScoreWithNoFiniteRatingFails(t *testing.T) {
	blocks := murphyBlocks()
	for i, a := range murphyAnchors {
		blocks[i].events = validStream(a.name, penta{200, 0, 0, 0, 0})
	}
	report, _ := estimated(t, blocks)
	if want := "no estimate: " + errNoFiniteEstimate.Error(); report.Valid() || report.Estimate != want {
		t.Errorf("estimate %q, want %q in a failed run", report.Estimate, want)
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
