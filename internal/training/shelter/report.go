package shelter

import (
	"fmt"
	"strconv"
	"strings"
)

const MinBelowZero = 2

var (
	verdicts = map[bool]string{false: "stop", true: "build"}
	yesNo    = map[bool]string{false: "no", true: "yes"}
)

type Report struct {
	Total     Stats
	Intervals [NumPatterns]Interval
}

func NewReport(blocks []Stats) (Report, error) {
	intervals, err := Intervals(blocks)
	if err != nil {
		return Report{}, err
	}
	return Report{Total: Total(blocks), Intervals: intervals}, nil
}

func (r *Report) BelowZero() int {
	n := 0
	for p := range NumRulePatterns {
		if r.Intervals[p].BelowZero() {
			n++
		}
	}
	return n
}

func (r *Report) Build() bool {
	return r.BelowZero() >= MinBelowZero
}

func (r *Report) Verdict() string {
	return fmt.Sprintf("stop rule: %d of the %d patterns a1, a2, b, c and d are outside the noise below 0; "+
		"at least %d are needed: %s\n", r.BelowZero(), NumRulePatterns, MinBelowZero, verdicts[r.Build()])
}

const (
	tableRow    = "%-8s %8s %9s %22s %8s %15s %9s\n"
	patternRow  = "%-8v %8d %+9.5f %22v %8s %15d %+9.5f\n"
	centreRow   = "%-8s %8d %+9.5f %22v %8s\n"
	overlapCell = "%7s"
)

func (r *Report) Table() string {
	var b strings.Builder
	pop := r.Total.Population
	fmt.Fprintf(&b, "population %d sides, mean residual %+.5f\n\n", pop.Count, pop.Mean())
	fmt.Fprintf(&b, tableRow, "pattern", "count", "mean", "95% interval", "below 0", "without: count", "mean")
	for p := range Pattern(NumRulePatterns) {
		shows, i, without := r.Total.Showing[p], r.Intervals[p], r.Total.Without[p]
		fmt.Fprintf(&b, patternRow, p, shows.Count, shows.Mean(), i, yesNo[i.BelowZero()],
			without.Count, without.Mean())
	}
	shows, i := r.Total.Showing[UncastledCentre], r.Intervals[UncastledCentre]
	fmt.Fprintf(&b, centreRow, UncastledCentre.String()+"*", shows.Count, shows.Mean(), i, yesNo[i.BelowZero()])
	fmt.Fprintf(&b, "* information only: %v is judged on its own sides, never part of the stop rule\n", UncastledCentre)
	writeOverlaps(&b, &r.Total)
	return b.String()
}

func writeOverlaps(b *strings.Builder, s *Stats) {
	b.WriteString("\noverlaps: the population's sides showing both patterns, a pattern's own count on the diagonal\n")
	fmt.Fprintf(b, overlapCell, "")
	for p := range Pattern(NumRulePatterns) {
		fmt.Fprintf(b, overlapCell, p)
	}
	for p := range Pattern(NumRulePatterns) {
		fmt.Fprintf(b, "\n"+overlapCell, p)
		for q := range Pattern(NumRulePatterns) {
			fmt.Fprintf(b, overlapCell, strconv.Itoa(s.Overlaps[p][q]))
		}
	}
	b.WriteString("\n")
}
