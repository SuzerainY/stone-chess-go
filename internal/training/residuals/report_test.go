package residuals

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
			text, ok := Gate(&before, &after, everyPattern)
			if ok != c.want {
				t.Fatalf("gate %v, want %v:\n%s", ok, c.want, text)
			}
		})
	}
}

func TestRookPatternsAreGatedOnlyAboveZero(t *testing.T) {
	cases := []struct {
		name          string
		before, after Measure
		want          bool
	}{
		{"within the noise before", measure(0.01, -0.001, 0.02), measure(0.05, 0.04, 0.06), true},
		{"beyond the noise below 0, so not gated", measure(-0.02, -0.03, -0.01), measure(-0.02, -0.03, -0.01), true},
		{"above 0 and halved", measure(0.02, 0.01, 0.03), measure(0.01, 0.005, 0.015), true},
		{"above 0 and not halved", measure(0.02, 0.01, 0.03), measure(0.015, 0.01, 0.02), false},
		{"above 0, overshot past half", measure(0.02, 0.01, 0.03), measure(-0.015, -0.02, -0.01), false},
	}
	rooks := PatternSet(0).with(RookOpen).with(RookHalfOpen)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var before, after [NumPatterns]Measure
			before[RookHalfOpen], after[RookHalfOpen] = c.before, c.after
			text, ok := Gate(&before, &after, rooks)
			if ok != c.want {
				t.Fatalf("gate %v, want %v:\n%s", ok, c.want, text)
			}
		})
	}
}

func TestTheTableSaysOnWhichSideOf0AnIntervalLies(t *testing.T) {
	for _, c := range []struct {
		m    Measure
		want string
	}{
		{measure(0.02, 0.01, 0.03), "above 0"},
		{measure(-0.02, -0.03, -0.01), "below 0"},
		{measure(0.01, -0.01, 0.03), "no"},
		{measure(0, 0, 0), "no"},
	} {
		if got := c.m.noiseVerdict(); got != c.want {
			t.Errorf("%+v: %q, want %q", c.m, got, c.want)
		}
	}
}

func reportOf(t *testing.T, patterns PatternSet, residuals ...float64) Report {
	t.Helper()
	r, err := NewReport(blocksOf(residuals...), patterns)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestGateLinesReadBackAsTheReportsMeasures(t *testing.T) {
	r := reportOf(t, everyPattern, -0.125, -0.25, -0.375)
	measures, gated, err := ParseGateLines("noise\n" + r.Table() + r.GateLines())
	if err != nil {
		t.Fatal(err)
	}
	if gated != everyPattern {
		t.Fatalf("gate lines for %v, want %v", gated, everyPattern)
	}
	for p := range NumPatterns {
		if measures[p] != r.Measures[p] {
			t.Errorf("%v: read %+v, want %+v", p, measures[p], r.Measures[p])
		}
	}
}

func TestParseGateLinesNamesThePatternsItRead(t *testing.T) {
	rooks := PatternSet(0).with(RookOpen).with(RookHalfOpen)
	r := reportOf(t, rooks, -0.125, -0.25)
	lines := r.GateLines()
	cases := []struct {
		name, text string
		want       PatternSet
	}{
		{"no lines", "", 0},
		{"both rook patterns", lines, rooks},
		{"one missing", strings.SplitAfter(lines, "\n")[1], PatternSet(0).with(RookHalfOpen)},
	}
	for _, c := range cases {
		if _, gated, err := ParseGateLines(c.text); err != nil || gated != c.want {
			t.Errorf("%s: %v, %v, want %v", c.name, gated, err, c.want)
		}
	}
}

func TestParseGateLinesRefusesABadLine(t *testing.T) {
	r := reportOf(t, everyPattern, -0.125, -0.25)
	lines := r.GateLines()
	cases := []struct {
		name, text string
		want       error
	}{
		{"one twice", lines + strings.SplitAfter(lines, "\n")[0], errRepeatedGate},
		{"a short line", "gate isolated 0.1 0.2\n", errGateLine},
		{"an unknown pattern", "gate passed 0.1 0.2 0.3\n", errGateLine},
		{"a bad number", "gate isolated 0.1 x 0.3\n", errGateLine},
		{"not a number", "gate isolated NaN 0.2 0.3\n", errGateLine},
		{"an infinite bound", "gate isolated 0.1 -Inf 0.3\n", errGateLine},
	}
	for _, c := range cases {
		if _, _, err := ParseGateLines(c.text); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestReportListsOnlyTheChosenPatterns(t *testing.T) {
	rooks := PatternSet(0).with(RookOpen).with(RookHalfOpen)
	r := reportOf(t, rooks, -0.125, -0.25)
	text := r.Table() + r.Overlaps() + r.Populations() + r.GateLines()
	for _, want := range []string{
		"rook-open ", "rook-half-open ", "rook-open and rook-half-open ",
		"each side has a rook and the phase is at least 6", "gate rook-open ", "gate rook-half-open ",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the report lacks %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"isolated", "backward", "doubled", "every position"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("the report names %q:\n%s", unwanted, text)
		}
	}
}

func FuzzParseGateLines(f *testing.F) {
	f.Add("gate isolated -0.01 -0.02 -0.005\ngate backward 0 -1 1\ngate doubled 0.5 0.25 0.75\n")
	f.Add("gate rook-open 0.01 0.005 0.02\ngate rook-half-open 0 -1 1\n")
	f.Add("gate isolated NaN 0 0\n")
	f.Add("")
	f.Fuzz(func(t *testing.T, text string) {
		measures, gated, err := ParseGateLines(text)
		if err != nil {
			return
		}
		again, gatedAgain, err := ParseGateLines(text)
		if err != nil || again != measures || gatedAgain != gated {
			t.Fatalf("%q read twice differently", text)
		}
		for p := range NumPatterns {
			if !gated.Has(p) && measures[p] != (Measure{}) {
				t.Fatalf("%q: %v has a measure but no gate line", text, p)
			}
		}
	})
}
