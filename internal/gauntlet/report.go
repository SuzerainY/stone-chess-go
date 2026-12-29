package gauntlet

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"text/tabwriter"
)

const (
	zReviewLimit      = 2.5
	minPlausibleScale = 0.67
	maxPlausibleScale = 1.5
	tableGap          = 2
	minDrawPercent    = 5
	maxDrawPercent    = 50
	tableHeader       = "anchor\tccrl\t±\tpairs\tscore\tdraws\texpected\tperformance\tweight\tz\tscale z\t"
	tableRow          = "%s\t%d\t%d\t%d\t%.1f%%\t%.1f%%\t%.1f%%\t%.0f\t%.3f\t%+.2f\t%s\t"
	signedZ           = "%+.2f"
	noScaleZ          = "-"
	readTheGames      = "; read the games before publishing"
	withheldEstimate  = "no estimate: it is withheld until every block is valid"
	passLine          = "PASS"
	failLine          = "FAIL"
	bandNear          = 100
	bandFar           = 350
	anchorsPerSide    = 2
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
	for _, p := range r.blocks {
		rep.Faults = append(rep.Faults, faultLines(p)...)
		rep.Reviews = append(rep.Reviews, faultReviews(p)...)
		rep.Reviews = append(rep.Reviews, prefixed("block "+p.slug+": ", p.reviews)...)
		rep.Problems = append(rep.Problems, prefixed("block "+p.slug+": ", p.result.problems)...)
	}
	if !rep.Valid() {
		rep.Estimate = withheldEstimate
		return rep
	}
	fitted := r.blocks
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
	sf, scaleErr := fitScale(samples)
	rep.Table = table(fitted, samples, f, scaleZColumn(sf, len(samples)))
	rep.Estimate = estimateLine(samples, f) + "\n" + bandLine(samples, f.rating) + "\n" + scaleLine(f, sf, scaleErr)
	rep.Reviews = append(rep.Reviews, scaleReviews(fitted, sf, scaleErr)...)
	rep.Reviews = append(rep.Reviews, drawReviews(fitted)...)
	return rep
}

func faultLines(p *played) []string {
	var lines []string
	for _, f := range p.result.anchorFaults {
		lines = append(lines, fmt.Sprintf("anchor fault in block %s, %s; %s; the score stands", p.slug,
			describeGame(f.game), f.basis))
	}
	return append(lines, prefixed("log "+p.slug+": ", p.logLines)...)
}

func faultReviews(p *played) []string {
	if len(p.result.anchorFaults) == 0 {
		return nil
	}
	return []string{fmt.Sprintf("block %s: anchor faults: %d; check each against the log lines before publishing",
		p.slug, len(p.result.anchorFaults))}
}

func scaleZColumn(sf scaleFit, n int) []string {
	column := slices.Repeat([]string{noScaleZ}, n)
	for i, z := range sf.z {
		column[i] = fmt.Sprintf(signedZ, z)
	}
	return column
}

func table(fitted []*played, samples []sample, f fit, scaleZ []string) string {
	rows := []string{tableHeader}
	for i, p := range fitted {
		s, a := samples[i], f.anchors[i]
		rows = append(rows, fmt.Sprintf(tableRow, p.result.anchor.Name, p.result.anchor.Rating,
			p.result.anchor.Margin, s.pairs.count(), percent*s.score(), drawPercent(&p.result),
			percent*a.expected, s.performance(), a.weight, a.z, scaleZ[i]))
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

func bandLine(samples []sample, rating float64) string {
	above, below := 0, 0
	for _, s := range samples {
		if inBand(s.rating - rating) {
			above++
		}
		if inBand(rating - s.rating) {
			below++
		}
	}
	return fmt.Sprintf("played anchors rated %d to %d from the estimate: %d above, %d below; %s", bandNear, bandFar,
		above, below, shortSides(above, below))
}

func inBand(distance float64) bool {
	return distance >= bandNear && distance <= bandFar
}

func shortSides(above, below int) string {
	switch {
	case above < anchorsPerSide && below < anchorsPerSide:
		return fmt.Sprintf("both sides are short of %d", anchorsPerSide)
	case above < anchorsPerSide:
		return fmt.Sprintf("the side above is short of %d", anchorsPerSide)
	case below < anchorsPerSide:
		return fmt.Sprintf("the side below is short of %d", anchorsPerSide)
	default:
		return fmt.Sprintf("neither side is short of %d", anchorsPerSide)
	}
}

func scaleLine(f fit, sf scaleFit, err error) string {
	if err != nil {
		return "scale fit (diagnostic): none, " + err.Error()
	}
	return fmt.Sprintf("scale fit (diagnostic): s = %.3f, R = %.1f; R minus the estimate, %+.1f, is part of the"+
		" systematic error, not a correction", sf.scale, sf.rating, sf.rating-f.rating)
}

func scaleReviews(fitted []*played, sf scaleFit, err error) []string {
	if err != nil {
		return []string{"scale fit: " + err.Error() + "; the anchors' fit to one logistic curve is unchecked"}
	}
	var lines []string
	if sf.scale < minPlausibleScale || sf.scale > maxPlausibleScale {
		lines = append(lines, fmt.Sprintf("scale fit: s = %.3f, outside %.2f to %.1f"+readTheGames,
			sf.scale, minPlausibleScale, maxPlausibleScale))
	}
	for i, p := range fitted {
		if z := sf.z[i]; math.Abs(z) > zReviewLimit {
			lines = append(lines, fmt.Sprintf("%s: scale-fit z = "+signedZ+", beyond ±%.1f"+readTheGames,
				p.result.anchor.Name, z, zReviewLimit))
		}
	}
	return lines
}

func drawReviews(fitted []*played) []string {
	var lines []string
	for _, p := range fitted {
		if d := drawPercent(&p.result); d < minDrawPercent || d > maxDrawPercent {
			lines = append(lines, fmt.Sprintf("%s: draw rate %.1f%%, outside %d%% to %d%%"+readTheGames,
				p.result.anchor.Name, d, minDrawPercent, maxDrawPercent))
		}
	}
	return lines
}
