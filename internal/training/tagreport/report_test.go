package tagreport

import (
	"regexp"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
)

func reportOf(t *testing.T, tally *Tally) string {
	t.Helper()
	var b strings.Builder
	if err := tally.Write(&b, "head\n"); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func sampleTally() *Tally {
	var tally Tally
	for b := range Buckets {
		tally.Add(b, rookEnding)
		tally.Add(b, untaggedEnding)
	}
	return &tally
}

func TestTheReportStartsWithItsHeadAndHasEachSection(t *testing.T) {
	text := reportOf(t, sampleTally())
	if !strings.HasPrefix(text, "head\npositions 2000\n") {
		t.Errorf("report starts %q", text[:min(len(text), 40)])
	}
	for _, section := range []string{"\ncounts\n", "\noverlaps, by lift\n", "\nuntagged 1000 50.000%\n"} {
		if !strings.Contains(text, section) {
			t.Errorf("no %q in the report", section)
		}
	}
	if strings.Contains(text, "\nvalues ") {
		t.Error("a report without values has a values section")
	}
}

func TestTheCountsGiveEachTagsCountShareAndInterval(t *testing.T) {
	text := reportOf(t, sampleTally())
	want := "rook-ending                         1000   50.000   50.000   50.000\n"
	if !strings.Contains(text, want) {
		t.Errorf("no line %q in\n%s", want, text)
	}
}

func TestOverlapsListOnlyPairsOfSpecificTagsThatCanHoldTogether(t *testing.T) {
	pairs := sampleTally().pairList()
	for _, p := range pairs {
		both := setOf(p.a, p.b)
		if positiontags.Excludes(p.a, p.b) || both.Specific() != both {
			t.Errorf("pair %s and %s is listed", p.a, p.b)
		}
	}
	text := reportOf(t, sampleTally())
	if want := "symmetric-pawn-files"; !strings.Contains(text, want+"           rook-ending") {
		t.Errorf("the pair symmetric-pawn-files and rook-ending is missing from\n%s", text)
	}
}

func TestOverlapsAreListedFromTheHighestLiftDown(t *testing.T) {
	var tally Tally
	context := setOf(positiontags.PhaseEndgame, positiontags.Men8Plus, positiontags.MaterialLevel)
	for b := range Buckets {
		tally.Add(b, context|setOf(positiontags.Outpost, positiontags.OpenCenter))
		tally.Add(b, context|setOf(positiontags.Outpost))
		tally.Add(b, context|setOf(positiontags.SpaceEdge))
	}
	text := reportOf(t, &tally)
	high := regexp.MustCompile(`open-center +outpost +1000 +666\.7 +1\.500\n`).FindStringIndex(text)
	low := regexp.MustCompile(`space-edge +outpost +0 +666\.7 +0\.000\n`).FindStringIndex(text)
	if high == nil || low == nil || high[0] > low[0] {
		t.Errorf("open-center with outpost, lift 1.5, should come before space-edge with outpost, lift 0, in\n%s", text)
	}
}

func TestTheValuesSectionGivesEachTagsMeanAndDifference(t *testing.T) {
	tally := sampleTally()
	for b := range Buckets {
		tally.AddValue(b, rookEnding, 1)
		tally.AddValue(b, untaggedEnding, 0)
	}
	text := reportOf(t, tally)
	if !strings.Contains(text, "\nvalues 2000, mean 0.5000 [0.5000, 0.5000]\n") {
		t.Errorf("no values head in\n%s", text)
	}
	want := "rook-ending                         1000    1.0000    1.0000    1.0000    0.5000    0.5000    0.5000\n"
	if !strings.Contains(text, want) {
		t.Errorf("no line %q in\n%s", want, text)
	}
}
