package shelter

import (
	"strings"
	"testing"
)

var (
	below = Interval{-0.03, -0.01}
	noise = Interval{-0.02, 0.01}
)

func TestBuildNeedsTwoRulePatternsOutsideTheNoise(t *testing.T) {
	cases := []struct {
		name      string
		intervals [NumPatterns]Interval
		build     bool
	}{
		{"none", [NumPatterns]Interval{noise, noise, noise, noise, noise, noise}, false},
		{"one", [NumPatterns]Interval{below, noise, noise, noise, noise, noise}, false},
		{"one and e", [NumPatterns]Interval{noise, noise, noise, noise, below, below}, false},
		{"two", [NumPatterns]Interval{noise, below, noise, below, noise, noise}, true},
		{"all", [NumPatterns]Interval{below, below, below, below, below, below}, true},
	}
	for _, c := range cases {
		r := Report{Intervals: c.intervals}
		verdict := r.Verdict()
		if r.Build() != c.build || !strings.HasSuffix(verdict, verdicts[c.build]+"\n") {
			t.Errorf("%s: Build() = %v, %q, want %v", c.name, r.Build(), verdict, c.build)
		}
	}
}

func TestTableShowsEveryPatternAndTheOverlaps(t *testing.T) {
	r, err := NewReport(blocksOf(-0.25, -0.5))
	if err != nil {
		t.Fatal(err)
	}
	table := r.Table()
	patterns, overlaps, _ := strings.Cut(table, "overlaps:")
	for first, want := range map[string]string{
		"population": "4 sides, mean residual -0.37500",
		"a1":         "4 -0.37500 [-0.50000, -0.25000] yes 0 +NaN",
		"d":          "4 -0.37500 [-0.50000, -0.25000] yes 0 +NaN",
		"e*":         "4 -0.37500 [-0.50000, -0.25000] yes",
	} {
		if got := rowsOf(patterns)[first]; got != want {
			t.Errorf("row %s = %q, want %q:\n%s", first, got, want, table)
		}
	}
	if got, want := rowsOf(overlaps)["b"], "4 4 4 4 4"; got != want {
		t.Errorf("overlaps of b = %q, want %q:\n%s", got, want, table)
	}
}

func rowsOf(text string) map[string]string {
	rows := map[string]string{}
	for line := range strings.Lines(text) {
		if fields := strings.Fields(line); len(fields) > 0 {
			rows[fields[0]] = strings.Join(fields[1:], " ")
		}
	}
	return rows
}
