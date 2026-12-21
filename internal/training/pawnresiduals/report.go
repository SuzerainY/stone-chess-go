package pawnresiduals

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	gateWord   = "gate"
	gateFields = 5
	halfShare  = 2
	tableRow   = "%-10s %8s %10s %22s %13s\n"
	patternRow = "%-10v %8d %+10.5f %22v %13s\n"
	gateLine   = gateWord + " %v %.8f %.8f %.8f\n"
)

var (
	errGateLine     = errors.New("want 'gate <pattern> <mean> <low> <high>'")
	errMissingGate  = errors.New("the report has no gate line for the pattern")
	errRepeatedGate = errors.New("the report has two gate lines for the pattern")
	yesNo           = map[bool]string{false: "no", true: "yes"}
	gateVerdicts    = map[bool]string{false: "fail", true: "pass"}
)

type Measure struct {
	Mean     float64
	Interval Interval
}

func (m Measure) BeyondNoise() bool {
	return !m.Interval.Contains(0)
}

type Report struct {
	Total    Stats
	Measures [NumPatterns]Measure
}

func NewReport(blocks []Stats) (Report, error) {
	intervals, err := Intervals(blocks)
	if err != nil {
		return Report{}, err
	}
	r := Report{Total: Total(blocks)}
	for p := range NumPatterns {
		r.Measures[p] = Measure{Mean: r.Total.Showing[p].Mean(), Interval: intervals[p]}
	}
	return r, nil
}

func (r *Report) Table() string {
	var b strings.Builder
	fmt.Fprintf(&b, tableRow, "pattern", "sides", "mean", "95% interval", "beyond noise")
	for p := range NumPatterns {
		m := r.Measures[p]
		fmt.Fprintf(&b, patternRow, p, r.Total.Showing[p].Count, m.Mean, m.Interval, yesNo[m.BeyondNoise()])
	}
	return b.String()
}

func (r *Report) GateLines() string {
	var b strings.Builder
	for p := range NumPatterns {
		m := r.Measures[p]
		fmt.Fprintf(&b, gateLine, p, m.Mean, m.Interval.Low, m.Interval.High)
	}
	return b.String()
}

func ParseGateLines(text string) ([NumPatterns]Measure, error) {
	var measures [NumPatterns]Measure
	var seen [NumPatterns]bool
	for line := range strings.Lines(text) {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != gateWord {
			continue
		}
		p, m, err := parseGateLine(fields)
		if err != nil {
			return measures, fmt.Errorf("%q: %w", strings.TrimSpace(line), err)
		}
		if seen[p] {
			return measures, fmt.Errorf("%v: %w", p, errRepeatedGate)
		}
		measures[p], seen[p] = m, true
	}
	for p := range NumPatterns {
		if !seen[p] {
			return measures, fmt.Errorf("%v: %w", p, errMissingGate)
		}
	}
	return measures, nil
}

func parseGateLine(fields []string) (Pattern, Measure, error) {
	if len(fields) != gateFields {
		return NumPatterns, Measure{}, errGateLine
	}
	p, ok := ParsePattern(fields[1])
	var values [3]float64
	var errs []error
	for i := range values {
		var err error
		values[i], err = strconv.ParseFloat(fields[2+i], 64)
		ok = ok && !math.IsNaN(values[i]) && !math.IsInf(values[i], 0)
		errs = append(errs, err)
	}
	if err := errors.Join(errs...); err != nil || !ok {
		return NumPatterns, Measure{}, errors.Join(errGateLine, err)
	}
	return p, Measure{Mean: values[0], Interval: Interval{Low: values[1], High: values[2]}}, nil
}

func passesGate(before, after Measure) bool {
	return halfShare*abs(after.Mean) <= abs(before.Mean) || after.Interval.Contains(0)
}

func abs(x float64) float64 {
	return max(x, -x)
}

func Gate(before, after *[NumPatterns]Measure) (string, bool) {
	var b strings.Builder
	all := true
	for p := range NumPatterns {
		if !before[p].BeyondNoise() {
			fmt.Fprintf(&b, "%v: within the noise before the fit, not gated\n", p)
			continue
		}
		ok := passesGate(before[p], after[p])
		all = all && ok
		fmt.Fprintf(&b, "%v: before %+.5f %v, after %+.5f %v: %s\n",
			p, before[p].Mean, before[p].Interval, after[p].Mean, after[p].Interval, gateVerdicts[ok])
	}
	fmt.Fprintf(&b, "after-fit gate: %s\n", gateVerdicts[all])
	return b.String(), all
}
