package tagreport

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

const percent = 100

type pair struct {
	a, b     positiontypes.Tag
	both     int
	expected float64
}

func total(counts *[Buckets]int) int {
	n := 0
	for _, x := range counts {
		n += x
	}
	return n
}

func tagTotals(counts *[Buckets]tagCounts) tagCounts {
	var totals tagCounts
	for b := range counts {
		for tag, n := range counts[b] {
			totals[tag] += n
		}
	}
	return totals
}

func (t *Tally) Write(w io.Writer, head string) error {
	var b strings.Builder
	b.WriteString(head)
	fmt.Fprintf(&b, "positions %d\n", total(&t.positions))
	t.writeCounts(&b)
	t.writeOverlaps(&b)
	t.writeUntagged(&b)
	t.writeValues(&b)
	_, err := io.WriteString(w, b.String())
	return err
}

func (t *Tally) writeCounts(b *strings.Builder) {
	estimates := make([]float64, positiontypes.NumTags)
	t.shares(UnitWeights(), estimates)
	intervals := bootstrap(int(positiontypes.NumTags), t.shares)
	totals := tagTotals(&t.tags)
	fmt.Fprintf(b, "\ncounts\n%-30s %9s %8s %8s %8s\n", "tag", "count", "share%", "low%", "high%")
	for tag := range positiontypes.NumTags {
		fmt.Fprintf(b, "%-30s %9d %8.3f %8.3f %8.3f\n", tag, totals[tag], percent*estimates[tag],
			percent*intervals[tag].low, percent*intervals[tag].high)
	}
}

func (t *Tally) pairList() []pair {
	totals := tagTotals(&t.tags)
	n := float64(total(&t.positions))
	var pairs []pair
	for a := range positiontypes.NumTags {
		for c := a + 1; c < positiontypes.NumTags; c++ {
			both := positiontypes.Set(1)<<a | positiontypes.Set(1)<<c
			if positiontypes.Excludes(a, c) || both.Specific() != both {
				continue
			}
			expected := float64(totals[a]) * float64(totals[c]) / n
			pairs = append(pairs, pair{a, c, t.pairs[a][c], expected})
		}
	}
	return pairs
}

func (p pair) lift() float64 {
	return float64(p.both) / p.expected
}

func (t *Tally) writeOverlaps(b *strings.Builder) {
	pairs := t.pairList()
	slices.SortStableFunc(pairs, func(x, y pair) int { return cmp.Compare(y.lift(), x.lift()) })
	fmt.Fprintf(b, "\noverlaps, by lift\n%-30s %-30s %9s %11s %8s\n", "tag", "tag", "both", "expected", "lift")
	for _, p := range pairs {
		fmt.Fprintf(b, "%-30s %-30s %9d %11.1f %8.3f\n", p.a, p.b, p.both, p.expected, p.lift())
	}
}

func (t *Tally) writeUntagged(b *strings.Builder) {
	n := float64(total(&t.positions))
	all := 0
	for phase := range t.untagged {
		for _, x := range t.untagged[phase] {
			all += x
		}
	}
	fmt.Fprintf(b, "\nuntagged %d %.3f%%\n%-30s", all, percent*float64(all)/n, "share% by phase and men")
	for men := range menBuckets {
		fmt.Fprintf(b, " %10s", positiontypes.Men2To5+positiontypes.Tag(men))
	}
	for phase := range phaseBands {
		fmt.Fprintf(b, "\n%-30s", positiontypes.PhasePawnEnding+positiontypes.Tag(phase))
		for _, x := range t.untagged[phase] {
			fmt.Fprintf(b, " %10.3f", percent*float64(x)/n)
		}
	}
	b.WriteString("\n")
}

func (t *Tally) writeValues(b *strings.Builder) {
	v := &t.values
	n := total(&v.positions)
	if n == 0 {
		return
	}
	size := int(positiontypes.NumTags) + 1
	means, differences := make([]float64, size), make([]float64, size)
	v.means(UnitWeights(), means)
	v.differences(UnitWeights(), differences)
	meanIntervals, differenceIntervals := bootstrap(size, v.means), bootstrap(size, v.differences)
	overall := meanIntervals[overallEstimate]
	fmt.Fprintf(b, "\nvalues %d, mean %.4f [%.4f, %.4f]\n%-30s %9s %9s %9s %9s %9s %9s %9s\n", n,
		means[overallEstimate], overall.low, overall.high, "tag", "count", "mean", "low", "high", "diff", "low", "high")
	totals := tagTotals(&v.tags)
	for tag := range positiontypes.NumTags {
		m, d := meanIntervals[tag], differenceIntervals[tag]
		fmt.Fprintf(b, "%-30s %9d %9.4f %9.4f %9.4f %9.4f %9.4f %9.4f\n", tag, totals[tag], means[tag], m.low,
			m.high, differences[tag], d.low, d.high)
	}
}
