package gauntlet

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

const busyWatch = "start 2026-12-09T20:00:00Z\r\n" +
	"at start: idle\r\n" +
	"sample 2026-12-09T20:00:00Z: tools: python.exe\n" +
	"sample 2026-12-09T20:01:00Z: engines: stockfish.exe; tools: go.exe python.exe\n" +
	"sample 2026-12-09T20:02:00Z: engines: fastchess.exe\n" +
	"end 2026-12-09T20:03:00Z\n" +
	"at end: stone: stone-abc.exe; anchor: alpha.exe; engines: stockfish.exe\n" +
	"fastchess exit 0\n"

func TestParseWatchCountsTheSamplesAndWhatEachClassSaw(t *testing.T) {
	w, err := parseWatch(strings.NewReader(busyWatch))
	if err != nil {
		t.Fatalf("parseWatch: %v", err)
	}
	if w.samples != 3 || w.looks != 5 || !w.ended {
		t.Errorf("parseWatch = %d samples, %d looks, ended %v; want 3, 5, true", w.samples, w.looks, w.ended)
	}
	want := [numWatchClasses]sighting{
		ownStone:     {1, "at the end check", []string{"stone-abc.exe"}},
		ownAnchor:    {1, "at the end check", []string{"alpha.exe"}},
		otherEngines: {3, "in the sample at 2026-12-09T20:01:00Z", []string{"stockfish.exe", "fastchess.exe"}},
		otherTools:   {2, "in the sample at 2026-12-09T20:00:00Z", []string{"python.exe", "go.exe"}},
	}
	for c, s := range w.sightings {
		if s.count != want[c].count || s.first != want[c].first || !slices.Equal(s.names, want[c].names) {
			t.Errorf("class %d saw %+v, want %+v", c, s, want[c])
		}
	}
}

func TestParseWatchRefusesABadFileAndNamesTheLine(t *testing.T) {
	cases := []struct {
		text string
		want error
		line string
	}{
		{"start 2026-12-09T20:00:00Z\nidle at start: yes\n", errWatchLine, "line 2"},
		{"start x\n", errWatchTime, "line 1"},
		{"at start: idle\nend 2026-12-09T20:00:00\n", errWatchTime, "line 2"},
		{"start2026-12-09T20:00:00Z\n", errWatchLine, "line 1"},
		{"fastchess exited 0\n", errWatchLine, "line 1"},
		{"at end: anchor:\n", errWatchState, "line 1"},
		{"sample 2026-12-09T20:00:00Z idle\n", errWatchLine, "line 1"},
		{"sample 2026-12-09 20:00:00: idle\n", errWatchTime, "line 1"},
		{"sample 2026-12-09T20:00:00+01:00: idle\n", errWatchTime, "line 1"},
		{"at start: busy\n", errWatchState, "line 1"},
		{"at end: engines:\n", errWatchState, "line 1"},
		{"at end: engines: \n", errWatchState, "line 1"},
		{"at end: cpu: stockfish.exe\n", errWatchState, "line 1"},
		{"at end: Engines: stockfish.exe\n", errWatchState, "line 1"},
		{"at end: tools: go.exe; \n", errWatchState, "line 1"},
		{"at end: tools: go.exe; tools: python.exe\n", errWatchState, "line 1"},
		{"at end: unwatched; tools: go.exe\n", errWatchState, "line 1"},
		{"at end: unwatched: go.exe\n", errWatchState, "line 1"},
		{"\n", errWatchLine, "line 1"},
	}
	for _, c := range cases {
		_, err := parseWatch(strings.NewReader(c.text))
		if !errors.Is(err, errWatch) || !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.line+":") {
			t.Errorf("parseWatch(%q) = %v, want %v at %s", c.text, err, c.want, c.line)
		}
	}
}

func TestParseWatchPassesOnAReadError(t *testing.T) {
	_, err := parseWatch(iotest.ErrReader(iotest.ErrTimeout))
	if !errors.Is(err, errWatch) || !errors.Is(err, iotest.ErrTimeout) {
		t.Errorf("parseWatch = %v, want the read error", err)
	}
}

func watchedStatus(t *testing.T, watch string) BlockStatus {
	t.Helper()
	blocks := murphyBlocks()
	blocks[0].watch = watch
	statuses, err := BlockStatuses(murphyRoster(t), writeRun(t, blocks...))
	if err != nil {
		t.Fatalf("BlockStatuses: %v", err)
	}
	return statuses[0]
}

func TestBlockStatusesReplaysABlockThatAnotherEngineShared(t *testing.T) {
	watch := "at start: idle\nsample 2026-12-09T20:00:00Z: idle\n" +
		"sample 2026-12-09T20:01:00Z: engines: stockfish.exe\nat end: idle\n"
	s := watchedStatus(t, watch)
	want := "other engines ran (stockfish.exe), first in the sample at 2026-12-09T20:01:00Z, in 1 of 4 checks and" +
		" samples: the machine was not idle; replay this block"
	if s.State != Invalid || s.Reason != want {
		t.Errorf("status = %+v, want invalid: %q", s, want)
	}
}

func TestBlockStatusesNamesTheRunsOwnStoneLeftRunningAsAPossibleStoneBug(t *testing.T) {
	s := watchedStatus(t, "at start: idle\nsample 2026-12-09T20:00:00Z: idle\nat end: stone: stone-abc.exe\n")
	want := "the run's own Stone (stone-abc.exe) was still running at the end check: did Stone not exit on quit?" +
		" Replay this block, and if it happens again, fix Stone"
	if s.State != Invalid || s.Reason != want {
		t.Errorf("status = %+v, want invalid: %q", s, want)
	}
}

func TestBlockStatusesReplaysABlockWhoseAnchorDidNotExitOnQuit(t *testing.T) {
	s := watchedStatus(t, "at start: idle\nsample 2026-12-09T20:00:00Z: idle\nat end: anchor: alpha.exe\n")
	want := "the block's own anchor (alpha.exe) was still running at the end check: it did not exit on quit;" +
		" replay this block"
	if s.State != Invalid || s.Reason != want {
		t.Errorf("status = %+v, want invalid: %q", s, want)
	}
}

func TestBlockStatusesReplaysABlockWhoseProcessesWereNotListed(t *testing.T) {
	s := watchedStatus(t, "at start: idle\nsample 2026-12-09T20:00:00Z: idle\n"+
		"sample 2026-12-09T20:01:00Z: unwatched\nat end: idle\n")
	want := "no processes were listed, first in the sample at 2026-12-09T20:01:00Z, in 1 of 4 checks and samples:" +
		" the machine could not be watched; replay this block"
	if s.State != Invalid || s.Reason != want {
		t.Errorf("status = %+v, want invalid: %q", s, want)
	}
}

func TestBlockStatusesReplaysABlockWhoseSamplingStopped(t *testing.T) {
	cases := map[string]string{
		"start 2026-12-09T20:00:00Z\nsample 2026-12-09T20:03:01Z: idle\nend 2026-12-09T20:04:00Z\n": "from" +
			" 2026-12-09T20:00:00Z to 2026-12-09T20:03:01Z",
		"start 2026-12-09T20:00:00Z\nsample 2026-12-09T20:00:00Z: idle\nsample 2026-12-09T20:01:00Z: idle\n" +
			"sample 2026-12-09T21:01:00Z: idle\nend 2026-12-09T21:02:00Z\n": "from 2026-12-09T20:01:00Z to" +
			" 2026-12-09T21:01:00Z",
		"start 2026-12-09T20:00:00Z\nsample 2026-12-09T20:00:00Z: idle\nend 2026-12-09T20:03:01Z\n": "from" +
			" 2026-12-09T20:00:00Z to 2026-12-09T20:03:01Z",
	}
	for watch, span := range cases {
		want := "sampling stopped: nothing was recorded " + span + ", more than 3m0s apart, so the machine was not" +
			" watched; replay this block"
		if s := watchedStatus(t, watch+"at end: idle\n"); s.State != Invalid || s.Reason != want {
			t.Errorf("%q gave %+v, want invalid: %q", watch, s, want)
		}
	}
}

func TestBlockStatusesKeepsABlockSampledAtMostThreeMinutesApartWithALateSample(t *testing.T) {
	watches := []string{
		"start 2026-12-09T20:00:00Z\nsample 2026-12-09T20:03:00Z: idle\nsample 2026-12-09T20:06:00Z: idle\n" +
			"end 2026-12-09T20:09:00Z\n",
		"start 2026-12-09T20:00:00Z\nsample 2026-12-09T20:00:00Z: idle\nsample 2026-12-09T20:00:30Z: idle\n" +
			"end 2026-12-09T20:00:30Z\n",
	}
	for _, watch := range watches {
		if s := watchedStatus(t, watch+"at end: idle\n"); s.State != Valid {
			t.Errorf("%q gave %+v, want valid", watch, s)
		}
	}
}

func TestBlockStatusesReplaysABlockWithoutASampleOrAnEndCheck(t *testing.T) {
	cases := map[string]string{
		"at start: idle\nat end: idle\n": "has no sample of the machine during the block",
		"at start: idle\nsample 2026-12-09T20:00:00Z: idle\nend 2026-12-09T20:01:00Z\n": "has no" +
			" end check",
	}
	for watch, want := range cases {
		if s := watchedStatus(t, watch); s.State != Invalid || !strings.Contains(s.Reason, want) {
			t.Errorf("%q gave %+v, want invalid: %q", watch, s, want)
		}
	}
}

func TestBlockStatusesCallsABlockWithoutABlockFileInvalid(t *testing.T) {
	blocks := murphyBlocks()
	run := writeRun(t, blocks...)
	if err := os.Remove(filepath.Join(run, blocks[0].slug, BlockFile)); err != nil {
		t.Fatal(err)
	}
	statuses, err := BlockStatuses(murphyRoster(t), run)
	if err != nil {
		t.Fatalf("BlockStatuses: %v", err)
	}
	if s := statuses[0]; s.State != Invalid || !strings.Contains(s.Reason, BlockFile) {
		t.Errorf("status = %+v, want invalid naming %s", s, BlockFile)
	}
}

func TestEstimateAsksForAReviewWhenToolsRanButKeepsTheBlock(t *testing.T) {
	blocks := murphyBlocks()
	blocks[2].watch = "at start: idle\nsample 2026-12-09T20:00:00Z: tools: python.exe\n" +
		"sample 2026-12-09T20:01:00Z: idle\nat end: tools: go.exe python.exe\n"
	report, out := estimated(t, blocks)
	want := "REVIEW block halogen-3-0: tools ran (python.exe go.exe), first in the sample at 2026-12-09T20:00:00Z," +
		" in 2 of 4 checks and samples; read the block's games for time losses and slow moves before publishing\n"
	if !report.Valid() || !strings.HasPrefix(report.Estimate, "CCRL Blitz estimate: 1854.0") ||
		!strings.Contains(out, want) {
		t.Errorf("Estimate printed\n%s\nwant the estimate and %q", out, want)
	}
}

func FuzzParseWatch(f *testing.F) {
	f.Add(busyWatch)
	f.Add(idleWatch)
	f.Add("sample 2026-12-09T20:00:00Z: tools: a b; tools: a\n")
	f.Add("at start: unwatched\nsample 2026-12-09T20:00:00Z: unwatched\nat end: idle\n")
	f.Fuzz(func(t *testing.T, text string) {
		w, err := parseWatch(strings.NewReader(text))
		if err != nil {
			return
		}
		if w.samples > w.looks {
			t.Errorf("%d samples among %d looks", w.samples, w.looks)
		}
		if u := w.unwatched; u.count > w.looks || (u.count > 0) != (u.first != "") || len(u.names) > 0 {
			t.Errorf("unwatched %+v among %d looks", u, w.looks)
		}
		for _, s := range w.sightings {
			if s.count > w.looks || (s.count > 0) != (len(s.names) > 0) || (s.count > 0) != (s.first != "") {
				t.Errorf("sighting %+v among %d looks", s, w.looks)
			}
		}
	})
}

func TestParseWatchReadsALastLineEndingInACarriageReturn(t *testing.T) {
	w, err := parseWatch(strings.NewReader("sample 2026-12-09T20:00:00Z: idle\r\nat end: tools: go.exe\r"))
	if err != nil || w.samples != 1 || !w.ended || !slices.Equal(w.sightings[otherTools].names, []string{"go.exe"}) {
		t.Errorf("parseWatch = %+v, %v; want one sample and the end check, without the carriage return", w, err)
	}
}
