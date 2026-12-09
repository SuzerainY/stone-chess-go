package gauntlet

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBlockStatusesJudgesEachBlockOnItsOwn(t *testing.T) {
	blocks := murphyBlocks()
	blocks[1].events.ending = "interrupted"
	blocks[2].identity = "another build\n"
	blocks[3].slug = "elsewhere"
	run := writeRun(t, blocks...)
	statuses, err := BlockStatuses(murphyRoster(t), run)
	if err != nil {
		t.Fatalf("BlockStatuses: %v", err)
	}
	want := []struct {
		state  BlockState
		reason string
	}{
		{Valid, ""},
		{Invalid, `the block ended with "interrupted", want "completed"`},
		{Valid, ""},
		{Missing, "block minimalchess-0-5 was not played: no identity.txt"},
	}
	if len(statuses) != len(want) {
		t.Fatalf("got %d statuses, want %d", len(statuses), len(want))
	}
	for i, w := range want {
		s := statuses[i]
		if s.Slug != Slug(murphyAnchors[i].name) || s.State != w.state || s.Reason != w.reason {
			t.Errorf("status %d = %+v, want %s %v %q", i, s, Slug(murphyAnchors[i].name), w.state, w.reason)
		}
	}
}

func TestBlockStatusesKeepsAStoneFaultFromBeingReplayed(t *testing.T) {
	blocks := murphyBlocks()
	for i := range 2 {
		g := &blocks[i].events.games[5]
		g.result, g.termination, g.reason = "1/2-1/2", "disconnect", "Stone disconnects"
	}
	blocks[1].faults = faultsHeader + "\n6\texternal\tWindows Update restarted the machine\n"
	statuses, err := BlockStatuses(murphyRoster(t), writeRun(t, blocks...))
	if err != nil {
		t.Fatalf("BlockStatuses: %v", err)
	}
	if s := statuses[0]; s.State != StoneFault || !strings.Contains(s.Reason, "fix Stone and rerun every block") {
		t.Errorf("an unexplained Stone fault gave %+v, want stone-fault asking for Stone to be fixed", s)
	}
	if s := statuses[1]; s.State != Invalid || !strings.Contains(s.Reason, "replay only this block") {
		t.Errorf("a fault recorded as external gave %+v, want invalid, to be replayed", s)
	}
}

func TestBlockStatusesCallsAnUnreadableBlockInvalid(t *testing.T) {
	blocks := murphyBlocks()
	run := writeRun(t, blocks...)
	if err := os.WriteFile(filepath.Join(run, blocks[0].slug, EventsFile), []byte("{\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(run, blocks[1].slug, EventsFile)); err != nil {
		t.Fatal(err)
	}
	statuses, err := BlockStatuses(murphyRoster(t), run)
	if err != nil {
		t.Fatalf("BlockStatuses: %v", err)
	}
	for i := range 2 {
		if s := statuses[i]; s.State != Invalid || !strings.HasPrefix(s.Reason, "block "+blocks[i].slug+": ") {
			t.Errorf("status %d = %+v, want invalid with the block's read error", i, s)
		}
	}
}

func TestBlockStatusesFailsAMissingEngineList(t *testing.T) {
	_, err := BlockStatuses(filepath.Join(t.TempDir(), "none.tsv"), t.TempDir())
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("BlockStatuses without an engine list = %v, want ErrNotExist", err)
	}
}

func TestWriteBlockStatusesPrintsOneLinePerBlock(t *testing.T) {
	statuses := []BlockStatus{
		{"rustic-alpha-2", Valid, ""},
		{"halogen-3-0", Invalid, "first problem\nsecond problem"},
		{"minimalchess-0-5", Missing, "block minimalchess-0-5 was not played: no identity.txt"},
	}
	var out strings.Builder
	if err := WriteBlockStatuses(&out, statuses); err != nil {
		t.Fatalf("WriteBlockStatuses: %v", err)
	}
	want := "rustic-alpha-2 valid\n" +
		"halogen-3-0 invalid first problem; second problem\n" +
		"minimalchess-0-5 missing block minimalchess-0-5 was not played: no identity.txt\n"
	if out.String() != want {
		t.Errorf("printed\n%s\nwant\n%s", out.String(), want)
	}
}

func TestBlockStatesHaveNames(t *testing.T) {
	for s := range numBlockStates {
		if s.String() == "" {
			t.Errorf("block state %d has no name", s)
		}
	}
}
