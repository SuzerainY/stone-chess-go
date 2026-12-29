package depthgain

import (
	"fmt"
	"io"
	"strings"
)

const percent = 100

var yesNo = [2]string{"no", "yes"}

func (r *Report) Write(w io.Writer, head string) error {
	var b strings.Builder
	b.WriteString(head)
	r.writePositions(&b)
	r.writeRankings(&b)
	r.writeChosen(&b)
	r.writeTests(&b)
	r.writeSide(&b)
	_, err := io.WriteString(w, b.String())
	return err
}

func (r *Report) WriteChosen(w io.Writer, head string) error {
	var b strings.Builder
	b.WriteString(head)
	for _, t := range r.Chosen {
		fmt.Fprintf(&b, "%v\n", t)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func (r *Report) writePositions(b *strings.Builder) {
	fmt.Fprintf(b, "\n%-12s %12s %12s %12s\n", "", Finding, Confirming, "all")
	fmt.Fprintf(b, "%-12s %12.0f %12.0f %12.0f\n", "positions", r.Positions[Finding], r.Positions[Confirming],
		r.Positions[allHalves])
	fmt.Fprintf(b, "%-12s %12.7f %12.7f %12.7f\n", "mean gain", r.MeanGain[Finding], r.MeanGain[Confirming],
		r.MeanGain[allHalves])
	fmt.Fprintf(b, "mean gain over all positions %.7f, 95%% interval from whole games [%.7f, %.7f]\n",
		r.MeanGain[allHalves], r.MeanLow, r.MeanHigh)
	b.WriteString(marginTexts[indicator(r.Gainful)](r))
}

var marginTexts = [2]func(r *Report) string{
	func(*Report) string {
		return "no margin: the mean gain over all positions is not above zero by its 95% interval, so no type " +
			"is chosen or judged, and step 3 compares S with R alone\n"
	},
	func(r *Report) string {
		return fmt.Sprintf("margin %.7f, %.0f%% of the mean gain over all positions\n", r.Margin, percent*marginShare)
	},
}

func (r *Report) writeRankings(b *strings.Builder) {
	fmt.Fprintf(b, "\nfinding half: ranks and chooses\n%-30s %10s %8s %8s %10s %10s %5s  %s\n", "type", "positions",
		"share%", "cells%", "gain", "beyond", "rank", "status")
	for _, f := range r.Rankings {
		fmt.Fprintf(b, "%-30v %10.0f %8.3f %8.2f %10.7f %10.7f %5d  %v\n", f.Tag, f.Positions,
			percent*f.Positions/r.Positions[Finding], percent*f.ShareOfCells, f.Gain, f.Beyond, f.Rank,
			f.Status)
	}
}

func (r *Report) writeChosen(b *strings.Builder) {
	names := make([]string, len(r.Chosen))
	for i, t := range r.Chosen {
		names[i] = t.String()
	}
	fmt.Fprintf(b, "\nchosen, in rank order: %s\n", strings.Join(names, " "))
	if r.TopTooWide {
		fmt.Fprintf(b, "the set is empty because the top-ranked type, %v, alone covers %.3f%% of the finding half, "+
			"more than %.0f%%\n", r.Top, percent*r.TopCoverage, percent*maxCoverage)
	}
	fmt.Fprintf(b, "coverage: finding %.3f%%, confirming %.3f%%, all %.3f%%\n", percent*r.Coverage[Finding],
		percent*r.Coverage[Confirming], percent*r.Coverage[allHalves])
	fmt.Fprintf(b, "step 3 trains the chosen types (at least %.0f%% of all positions): %s\n",
		percent*minTrainedCoverage, yesNo[indicator(r.Trained)])
}

func (r *Report) writeTests(b *strings.Builder) {
	b.WriteString(testsHeads[indicator(r.Gainful)](len(r.Tests)))
	fmt.Fprintf(b, "%-30s %10s %10s %10s %10s %10s %10s  %s\n", "type", "beyond", "error", "p", "tail", "low",
		"high", "outcome")
	for _, x := range r.Tests {
		fmt.Fprintf(b, "%-30v %10.7f %10.7f %10.3g %10.3g %10.7f %10.7f  %v\n", x.Tag, x.Beyond, x.Error, x.P,
			x.Tail, x.Low, x.High, x.Outcome)
	}
}

var testsHeads = [2]func(n int) string{
	func(n int) string {
		return fmt.Sprintf("\nconfirming half: %d types, none judged, for there is no mean gain\n"+
			"low and high: each type's own 95%% interval\n", n)
	},
	func(n int) string {
		return fmt.Sprintf("\nconfirming half: reports once, Holm across %d types at %.1f%% a tail\n"+
			"low and high: the interval at Holm's level for its rank, not a joint 95%% set\n", n, percent*familyTail)
	},
}

func (r *Report) writeSide(b *strings.Builder) {
	b.WriteString("\nalso reported, over all positions, deciding nothing\nfifths of the swing:")
	all := &r.side[overall]
	for k := range numFifths {
		n := binSums(&all.swing, r.fifths[k], r.fifths[k+1]).n
		fmt.Fprintf(b, " [%.4f, %.4f) %.1f%%", float64(r.fifths[k])/SwingBins, float64(r.fifths[k+1])/SwingBins,
			percent*n/all.n)
	}
	fmt.Fprintf(b, "\n%-30s %10s %10s %10s %10s", "type", "positions", "gain", "change", "gain/chg")
	for k := range numFifths {
		fmt.Fprintf(b, " %10s", fmt.Sprintf("fifth %d", k+1))
	}
	r.writeSideRow(b, "all", all)
	for _, t := range specificTags() {
		r.writeSideRow(b, t.String(), &r.side[t])
	}
	b.WriteString("\n")
}

func (r *Report) writeSideRow(b *strings.Builder, name string, s *sideSums) {
	fmt.Fprintf(b, "\n%-30s %10.0f %10.7f %10.7f %10.5f", name, s.n, s.gain/s.n, s.change/s.n, s.gain/s.change)
	for k := range numFifths {
		x := binSums(&s.swing, r.fifths[k], r.fifths[k+1])
		fmt.Fprintf(b, " %10.7f", x.gain/x.n)
	}
}

func binSums(swing *[SwingBins]sums, from, to int) sums {
	var total sums
	for _, s := range swing[from:to] {
		total.addWeighted(s, 1)
	}
	return total
}
