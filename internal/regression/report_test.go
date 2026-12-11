package regression

import (
	"strings"
	"testing"
)

func TestWriteReportWritesARowPerEntryThenTheSummary(t *testing.T) {
	suite := parse(t, twoSuite)
	results := []Result{
		{entry: &suite[0], played: uciMove(t, &suite[0].position, "g1f3")},
		{entry: &suite[1], played: uciMove(t, &suite[1].position, "e5d4")},
	}
	var b strings.Builder
	if err := WriteReport(&b, results); err != nil {
		t.Fatal(err)
	}
	want := "id\ttag\tkind\tmoves\tplayed\tresult\n" +
		"start\topen\tbm\te4 d4\tNf3\tfailed\n" +
		"fifty\tfifty\tam\tKd6 Kd5 Rg4 h2\tKd4\tsolved\n" +
		"Suite: 1/2 (open 0/1, fifty 1/1)\n"
	if got := b.String(); got != want {
		t.Errorf("report\n%s\nwant\n%s", got, want)
	}
}

func TestSummaryListsTagsInTheirFixedOrder(t *testing.T) {
	suite := parse(t, fiftyEPD+"\n"+startEPD+"\n"+strings.Replace(startEPD, `"start"; tag open`, `"tac"; tag tac`, 1))
	results := make([]Result, len(suite))
	for i := range suite {
		results[i] = Result{entry: &suite[i], played: suite[i].moves[0]}
	}
	if got, want := summary(results), "Suite: 2/3 (open 1/1, tac 1/1, fifty 0/1)"; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
}
