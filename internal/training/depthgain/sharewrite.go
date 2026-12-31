package depthgain

import (
	"fmt"
	"io"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

type shareRow struct {
	name   string
	format string
	value  func(c *ShareColumn) float64
}

func setRows(set gainSet) []shareRow {
	return []shareRow{
		{"positions", "%12.0f", func(c *ShareColumn) float64 { return c.sets[set].n }},
		{"coverage%", "%12.3f", func(c *ShareColumn) float64 { return percent * c.sets[set].n / c.sets[allSet].n }},
		{"mean gain", "%12.7f", func(c *ShareColumn) float64 { return c.sets[set].gain / c.sets[set].n }},
		{"gain share%", "%12.3f", func(c *ShareColumn) float64 { return percent * c.sets.share(set) }},
		{"95% low", "%12.3f", func(c *ShareColumn) float64 { return percent * c.low[set] }},
		{"95% high", "%12.3f", func(c *ShareColumn) float64 { return percent * c.high[set] }},
	}
}

var cutRows = []shareRow{
	{"cut swing", "%12.7f", func(c *ShareColumn) float64 { return c.cut.swing }},
	{"above the cut", "%12.0f", func(c *ShareColumn) float64 { return c.cut.above }},
	{"tied at it", "%12.0f", func(c *ShareColumn) float64 { return c.cut.tied }},
	{"of them taken", "%12.0f", func(c *ShareColumn) float64 { return c.cut.taken }},
}

var differenceRows = []shareRow{
	{"points", "%12.3f", func(c *ShareColumn) float64 {
		return percent * (c.sets.share(swingSet) - c.sets.share(unionSet))
	}},
	{"95% low", "%12.3f", func(c *ShareColumn) float64 { return percent * c.diffLow }},
	{"95% high", "%12.3f", func(c *ShareColumn) float64 { return percent * c.diffHigh }},
}

var allRows = []shareRow{
	{"positions", "%12.0f", func(c *ShareColumn) float64 { return c.sets[allSet].n }},
	{"mean gain", "%12.7f", func(c *ShareColumn) float64 { return c.sets[allSet].gain / c.sets[allSet].n }},
}

func (r *ShareReport) Write(w io.Writer, head string) error {
	var b strings.Builder
	b.WriteString(head)
	fmt.Fprintf(&b, "chosen: %s\n", tagNames(r.Chosen))
	fmt.Fprintf(&b, "share: a set's gain divided by the gain of all positions in the same column; 95%% intervals "+
		"from %s\n", "whole games, as for the mean gain, with each set's cut held fixed")
	r.writeSection(&b, "all positions", allRows)
	r.writeSection(&b, "the union of the chosen types, each position counted once", setRows(unionSet))
	r.writeSection(&b, "the swing at the union's coverage: positions from the largest swing down, each column "+
		"cut on its own positions; positions tied at the cut are taken in proportion, at their mean gain, so "+
		"the coverage is the union's exactly and the order of the positions does not matter",
		append(append([]shareRow{}, cutRows...), setRows(swingSet)...))
	r.writeSection(&b, "the swing's share minus the union's, in percentage points, from the same resamples",
		differenceRows)
	r.writeSection(&b, fmt.Sprintf("the swing's top fifth: fifth 5 of the depth-gain report, swing from %.4f, "+
		"cut once on all positions", r.TopFrom), setRows(topSet))
	_, err := io.WriteString(w, b.String())
	return err
}

func (r *ShareReport) writeSection(b *strings.Builder, title string, rows []shareRow) {
	fmt.Fprintf(b, "\n%s\n%-14s %12s %12s %12s\n", title, "", Finding, Confirming, "all")
	for _, row := range rows {
		fmt.Fprintf(b, "%-14s", row.name)
		for c := range r.Columns {
			fmt.Fprintf(b, " "+row.format, row.value(&r.Columns[c]))
		}
		b.WriteString("\n")
	}
}

func tagNames(s positiontypes.Set) string {
	var names []string
	for t := range positiontypes.NumTags {
		if s&(positiontypes.Set(1)<<t) != 0 {
			names = append(names, t.String())
		}
	}
	return strings.Join(names, " ")
}
