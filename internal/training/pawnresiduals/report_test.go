package pawnresiduals

import (
	"errors"
	"strings"
	"testing"
)

func measure(mean, low, high float64) Measure {
	return Measure{Mean: mean, Interval: Interval{Low: low, High: high}}
}

func TestGateJudgesOnlyThePatternsBeyondTheNoiseBefore(t *testing.T) {
	cases := []struct {
		name          string
		before, after Measure
		want          bool
	}{
		{"within the noise before, so not gated", measure(-0.01, -0.02, 0.001), measure(-0.05, -0.06, -0.04), true},
		{"halved", measure(-0.02, -0.03, -0.01), measure(-0.01, -0.015, -0.005), true},
		{"crossed zero within half", measure(-0.02, -0.03, -0.01), measure(0.01, 0.005, 0.015), true},
		{"after holds zero", measure(-0.02, -0.03, -0.01), measure(-0.015, -0.03, 0.001), true},
		{"not halved", measure(-0.02, -0.03, -0.01), measure(-0.015, -0.02, -0.01), false},
		{"overshot past half", measure(-0.02, -0.03, -0.01), measure(0.015, 0.01, 0.02), false},
		{"beyond the noise above zero", measure(0.02, 0.01, 0.03), measure(0.015, 0.01, 0.02), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := [NumPatterns]Measure{measure(0, -1, 1), measure(0, -1, 1), measure(0, -1, 1)}
			after := before
			before[Backward], after[Backward] = c.before, c.after
			text, ok := Gate(&before, &after)
			if ok != c.want {
				t.Fatalf("gate %v, want %v:\n%s", ok, c.want, text)
			}
		})
	}
}

func reportOf(t *testing.T, residuals ...float64) Report {
	t.Helper()
	r, err := NewReport(blocksOf(residuals...))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestGateLinesReadBackAsTheReportsMeasures(t *testing.T) {
	r := reportOf(t, -0.125, -0.25, -0.375)
	measures, err := ParseGateLines("noise\n" + r.Table() + r.GateLines())
	if err != nil {
		t.Fatal(err)
	}
	for p := range NumPatterns {
		if measures[p] != r.Measures[p] {
			t.Errorf("%v: read %+v, want %+v", p, measures[p], r.Measures[p])
		}
	}
}

func TestParseGateLinesRefusesAnIncompleteReport(t *testing.T) {
	r := reportOf(t, -0.125, -0.25)
	lines := r.GateLines()
	cases := []struct {
		name, text string
		want       error
	}{
		{"no lines", "", errMissingGate},
		{"one missing", strings.Join(strings.SplitAfter(lines, "\n")[1:], ""), errMissingGate},
		{"one twice", lines + strings.SplitAfter(lines, "\n")[0], errRepeatedGate},
		{"a short line", "gate isolated 0.1 0.2\n", errGateLine},
		{"an unknown pattern", "gate passed 0.1 0.2 0.3\n", errGateLine},
		{"a bad number", "gate isolated 0.1 x 0.3\n", errGateLine},
		{"not a number", "gate isolated NaN 0.2 0.3\n", errGateLine},
		{"an infinite bound", "gate isolated 0.1 -Inf 0.3\n", errGateLine},
	}
	for _, c := range cases {
		if _, err := ParseGateLines(c.text); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestTableNamesEveryPattern(t *testing.T) {
	r := reportOf(t, -0.125, -0.25)
	table := r.Table()
	for p := range NumPatterns {
		if !strings.Contains(table, p.String()) {
			t.Errorf("the table lacks %v:\n%s", p, table)
		}
	}
}

func FuzzParseGateLines(f *testing.F) {
	f.Add("gate isolated -0.01 -0.02 -0.005\ngate backward 0 -1 1\ngate doubled 0.5 0.25 0.75\n")
	f.Add("gate isolated NaN 0 0\n")
	f.Add("")
	f.Fuzz(func(t *testing.T, text string) {
		measures, err := ParseGateLines(text)
		if err != nil {
			return
		}
		again, err := ParseGateLines(text)
		if err != nil || again != measures {
			t.Fatalf("%q read twice differently", text)
		}
	})
}
