package regression

import (
	"strings"
	"testing"
)

func TestWriteReportWritesARowPerEntryThenTheSummary(t *testing.T) {
	suite := parse(t, twoSuite)
	results := []Result{
		{entry: &suite[0], played: uciMove(t, &suite[0].position, "g1f3"), depth: 7},
		{entry: &suite[1], played: uciMove(t, &suite[1].position, "e5d4"), depth: 14},
	}
	var b strings.Builder
	if err := WriteReport(&b, results); err != nil {
		t.Fatal(err)
	}
	want := "id\ttag\tkind\tmoves\tplayed\tresult\tdepth\n" +
		"start\topen\tbm\te4 d4\tNf3\tfailed\t7\n" +
		"fifty\tfifty\tam\tKd6 Kd5 Rg4 h2\tKd4\tsolved\t14\n" +
		"Suite: 1/2 (open 0/1, fifty 1/1), depth 7-14, median 7\n"
	if got := b.String(); got != want {
		t.Errorf("report\n%s\nwant\n%s", got, want)
	}
}

func TestSummaryListsTagsInTheirFixedOrder(t *testing.T) {
	suite := parse(t, fiftyEPD+"\n"+startEPD+"\n"+strings.Replace(startEPD, `"start"; tag open`, `"tac"; tag tac`, 1))
	results := make([]Result, len(suite))
	for i := range suite {
		results[i] = Result{entry: &suite[i], played: suite[i].moves[0], depth: 9}
	}
	if got, want := summary(results), "Suite: 2/3 (open 1/1, tac 1/1, fifty 0/1), depth 9-9, median 9"; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
}

func TestDepthSummaryGivesTheRangeAndTheLowerMedian(t *testing.T) {
	tests := []struct {
		name   string
		depths []int
		want   string
	}{
		{"one entry", []int{8}, ", depth 8-8, median 8"},
		{"an odd count, unsorted", []int{9, 6, 17}, ", depth 6-17, median 9"},
		{"an even count takes the lower middle", []int{10, 7, 6, 8}, ", depth 6-10, median 7"},
		{"no entries", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := make([]Result, len(tt.depths))
			for i, d := range tt.depths {
				results[i] = Result{depth: d}
			}
			if got := depthSummary(results); got != tt.want {
				t.Errorf("depthSummary(%v) = %q, want %q", tt.depths, got, tt.want)
			}
		})
	}
}
