package residuals

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	gateWord      = "gate"
	gateFields    = 5
	halfShare     = 2
	tableRow      = "%-14s %9s %8s %10s %22s %13s %8s %10s\n"
	patternRow    = "%-14v %9d %8d %+10.5f %22v %13s %8d %+10.5f\n"
	overlapRow    = "%-31s %8d\n"
	populationRow = "%-14v %s\n"
	gateLine      = gateWord + " %v %.8f %.8f %.8f\n"
)

var (
	errGateLine     = errors.New("want 'gate <pattern> <mean> <low> <high>'")
	errRepeatedGate = errors.New("the report has two gate lines for the pattern")
	noiseVerdicts   = [3]string{"no", "above 0", "below 0"}
	gateVerdicts    = map[bool]string{false: "fail", true: "pass"}
)

type Measure struct {
	Mean     float64
	Interval Interval
}

func (m Measure) BeyondNoise() bool {
	return !m.Interval.Contains(0)
}

func (m Measure) AboveNoise() bool {
	return m.Interval.Low > 0
}

func (m Measure) noiseVerdict() string {
	return noiseVerdicts[oneIfTrue[m.AboveNoise()]+2*oneIfTrue[m.Interval.High < 0]]
}

type gatedSide uint8

const (
	eitherSide gatedSide = iota
	aboveZero
	numGatedSides
)

var (
	gatedSideOf = [NumPatterns]gatedSide{
		Isolated: eitherSide, Backward: eitherSide, Doubled: eitherSide,
		RookOpen: aboveZero, RookHalfOpen: aboveZero,
	}
	gatedSideNames = [numGatedSides]string{eitherSide: "beyond the noise", aboveZero: "beyond the noise above 0"}
	gatedSideTests = [numGatedSides]func(Measure) bool{eitherSide: Measure.BeyondNoise, aboveZero: Measure.AboveNoise}
)

func gated(p Pattern, before Measure) bool {
	return gatedSideTests[gatedSideOf[p]](before)
}

type Report struct {
	Total    Stats
	Patterns PatternSet
	Measures [NumPatterns]Measure
}

func NewReport(blocks []Stats, patterns PatternSet) (Report, error) {
	intervals, err := Intervals(blocks, patterns)
	if err != nil {
		return Report{}, err
	}
	r := Report{Total: Total(blocks), Patterns: patterns}
	for p := range patterns.All() {
		r.Measures[p] = Measure{Mean: r.Total.Patterns[p].Showing.Mean(), Interval: intervals[p]}
	}
	return r, nil
}

func (r *Report) Table() string {
	var b strings.Builder
	fmt.Fprintf(&b, tableRow,
		"pattern", "positions", "sides", "mean", "95% interval", "beyond noise", "without", "mean")
	for p := range r.Patterns.All() {
		m, ps := r.Measures[p], &r.Total.Patterns[p]
		fmt.Fprintf(&b, patternRow, p, ps.Positions, ps.Showing.Count, m.Mean, m.Interval, m.noiseVerdict(),
			ps.Without.Count, ps.Without.Mean())
	}
	return b.String()
}

func (r *Report) Overlaps() string {
	var b strings.Builder
	b.WriteString("sides showing both patterns\n")
	for p := range r.Patterns.All() {
		for q := range r.Patterns.All() {
			if p < q {
				fmt.Fprintf(&b, overlapRow, p.String()+" and "+q.String(), r.Total.Both[p][q])
			}
		}
	}
	return b.String()
}

func (r *Report) Populations() string {
	var b strings.Builder
	b.WriteString("population of each pattern\n")
	for p := range r.Patterns.All() {
		fmt.Fprintf(&b, populationRow, p, populationOf[p])
	}
	return b.String()
}

func (r *Report) GateLines() string {
	var b strings.Builder
	for p := range r.Patterns.All() {
		m := r.Measures[p]
		fmt.Fprintf(&b, gateLine, p, m.Mean, m.Interval.Low, m.Interval.High)
	}
	return b.String()
}

func ParseGateLines(text string) ([NumPatterns]Measure, PatternSet, error) {
	var measures [NumPatterns]Measure
	var seen PatternSet
	for line := range strings.Lines(text) {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != gateWord {
			continue
		}
		p, m, err := parseGateLine(fields)
		if err != nil {
			return measures, seen, fmt.Errorf("%q: %w", strings.TrimSpace(line), err)
		}
		if seen.Has(p) {
			return measures, seen, fmt.Errorf("%v: %w", p, errRepeatedGate)
		}
		measures[p], seen = m, seen.with(p)
	}
	return measures, seen, nil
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

func Gate(before, after *[NumPatterns]Measure, patterns PatternSet) (string, bool) {
	var b strings.Builder
	all := true
	for p := range patterns.All() {
		if !gated(p, before[p]) {
			fmt.Fprintf(&b, "%v: not %s before the fit, not gated\n", p, gatedSideNames[gatedSideOf[p]])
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
