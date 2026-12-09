package gauntlet

import (
	"fmt"
	"io"
	"math"
	"strings"
	"text/tabwriter"
)

const (
	zReviewLimit   = 2.5
	tableGap       = 2
	minDrawPercent = 5
	maxDrawPercent = 50
	tableHeader    = "anchor\tccrl\t±\tpairs\tscore\tdraws\texpected\tperformance\tweight\tz\t"
	tableRow       = "%s\t%d\t%d\t%d\t%.1f%%\t%.1f%%\t%.1f%%\t%.0f\t%.3f\t%+.2f\t"
	passLine       = "PASS"
	failLine       = "FAIL"
)

type Report struct {
	Table    string
	Estimate string
	Faults   []string
	Reviews  []string
	Problems []string
}

func (r *Report) Valid() bool {
	return len(r.Problems) == 0
}

func (r *Report) Write(w io.Writer) error {
	lines := []string{r.Table + r.Estimate}
	lines = append(lines, r.Faults...)
	lines = append(lines, prefixed("REVIEW ", r.Reviews)...)
	lines = append(lines, prefixed(failLine+" ", r.Problems)...)
	lines = append(lines, verdict(r.Valid()))
	if _, err := io.WriteString(w, strings.Join(lines, "\n")+"\n"); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func prefixed(prefix string, lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = prefix + line
	}
	return out
}

func verdict(valid bool) string {
	return map[bool]string{true: passLine, false: failLine}[valid]
}

func (r *run) report() Report {
	rep := Report{Problems: r.problems}
	var fitted []*played
	for _, p := range r.blocks {
		rep.Faults = append(rep.Faults, faultLines(p)...)
		rep.Problems = append(rep.Problems, prefixed("block "+p.slug+": ", p.result.problems)...)
		if p.result.valid() {
			fitted = append(fitted, p)
		}
	}
	samples := make([]sample, len(fitted))
	for i, p := range fitted {
		samples[i] = sample{float64(p.result.anchor.Rating), float64(p.result.anchor.Margin), p.result.pairs}
	}
	f, err := fitRating(samples)
	if err != nil {
		rep.Estimate = "no estimate: " + err.Error()
		rep.Problems = append(rep.Problems, rep.Estimate)
		return rep
	}
	rep.Table = table(fitted, samples, f)
	rep.Estimate = estimateLine(samples, f)
	rep.Reviews = reviews(fitted, f)
	return rep
}

func faultLines(p *played) []string {
	var lines []string
	for _, g := range p.result.anchorFaults {
		lines = append(lines, fmt.Sprintf("anchor fault in block %s, %s; scored as fastchess scored it",
			p.slug, describeGame(g)))
	}
	return append(lines, prefixed("log "+p.slug+": ", p.logLines)...)
}

func table(fitted []*played, samples []sample, f fit) string {
	rows := []string{tableHeader}
	for i, p := range fitted {
		s, a := samples[i], f.anchors[i]
		rows = append(rows, fmt.Sprintf(tableRow, p.result.anchor.Name, p.result.anchor.Rating,
			p.result.anchor.Margin, s.pairs.count(), percent*s.score(), drawPercent(&p.result),
			percent*a.expected, s.performance(), a.weight, a.z))
	}
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 0, 0, tableGap, ' ', 0)
	if _, err := io.WriteString(w, strings.Join(rows, "\n")+"\n"); err != nil {
		return err.Error()
	}
	if err := w.Flush(); err != nil {
		return err.Error()
	}
	return b.String()
}

func drawPercent(res *blockResult) float64 {
	return percent * float64(res.draws) / float64(res.games)
}

func estimateLine(samples []sample, f fit) string {
	games := 0.0
	for _, s := range samples {
		games += s.games()
	}
	return fmt.Sprintf("CCRL Blitz estimate: %.1f ± %.1f (95%%, games and anchors), ± %.1f (95%%, games only),"+
		" %.0f games against %d anchors", f.rating, f.total95(), f.games95(), games, len(samples))
}

func reviews(fitted []*played, f fit) []string {
	var lines []string
	for i, p := range fitted {
		name := p.result.anchor.Name
		if z := f.anchors[i].z; math.Abs(z) > zReviewLimit {
			lines = append(lines, fmt.Sprintf("%s: z = %+.2f, beyond ±%.1f; read the games before publishing",
				name, z, zReviewLimit))
		}
		if d := drawPercent(&p.result); d < minDrawPercent || d > maxDrawPercent {
			lines = append(lines, fmt.Sprintf("%s: draw rate %.1f%%, outside %d%% to %d%%; read the games before"+
				" publishing", name, d, minDrawPercent, maxDrawPercent))
		}
	}
	return lines
}
