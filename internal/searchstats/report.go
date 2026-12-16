package searchstats

import (
	"cmp"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/bench"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	percent      = 100
	cutoffHeader = "move\thash\tnoisy\tquiet\tall\tall cumulative\tquiet cumulative\n"
)

func Run(w io.Writer) error {
	r, err := bench.Run(search.DefaultHashMB)
	if err != nil {
		return fmt.Errorf("run bench: %w", err)
	}
	return Write(w, &r)
}

func Write(w io.Writer, r *bench.Result) error {
	var b strings.Builder
	all, quiet := totals(&r.Cutoffs)
	fmt.Fprintf(&b, "bench: %d nodes, %d beta cutoffs in the main search\n", r.Nodes, all)
	fmt.Fprintf(&b, "second searches: %d, %s per node, %d failing low\n",
		r.Researches.Searched, share(r.Researches.Searched, r.Nodes), r.Researches.FailedLow)
	fmt.Fprintf(&b, "reductions: %d moves reduced, %d verified at full depth, %d failing high, %s of those reduced\n",
		r.Reductions.Reduced, r.Reductions.Verified, r.Reductions.FailedHigh,
		share(r.Reductions.FailedHigh, r.Reductions.Reduced))
	futile, futileDepths := byDepth(&r.Prunings.ReverseFutility)
	fmt.Fprintf(&b, "reverse futility: %d nodes pruned, %s of nodes, by depth %s\n",
		futile, share(futile, r.Nodes), futileDepths)
	late, lateDepths := byDepth(&r.Prunings.LateMoves)
	fmt.Fprintf(&b, "late moves: %d quiet moves skipped, %s per node, by depth %s\n",
		late, share(late, r.Nodes), lateDepths)
	losing, losingDepths := byDepth(&r.Prunings.LosingCaptures)
	fmt.Fprintf(&b, "losing captures: %d skipped, %s per node, by depth %s\n",
		losing, share(losing, r.Nodes), losingDepths)
	hopeless, hopelessDepths := byDepth(&r.Prunings.Futility)
	fmt.Fprintf(&b, "futility: %d quiet moves skipped, %s per node, by depth %s\n",
		hopeless, share(hopeless, r.Nodes), hopelessDepths)
	b.WriteString(cutoffHeader)
	var allSoFar, quietSoFar uint64
	for slot := range search.CutoffSlots {
		cells := column(&r.Cutoffs, slot)
		allSoFar += cells[search.NumCutoffKinds]
		quietSoFar += cells[search.QuietCutoff]
		fmt.Fprintf(&b, "%s\t%d\t%d\t%d\t%d\t%s\t%s\n", moveLabel(slot),
			cells[search.HashMoveCutoff], cells[search.NoisyCutoff], cells[search.QuietCutoff],
			cells[search.NumCutoffKinds], share(allSoFar, all), share(quietSoFar, quiet))
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func byDepth(counts *[search.MaxPly + 1]uint64) (uint64, string) {
	var all uint64
	var depths []string
	for depth, n := range counts {
		all += n
		if n != 0 {
			depths = append(depths, fmt.Sprintf("%d: %d", depth, n))
		}
	}
	return all, cmp.Or(strings.Join(depths, ", "), "none")
}

func column(c *search.Cutoffs, slot int) [search.NumCutoffKinds + 1]uint64 {
	var cells [search.NumCutoffKinds + 1]uint64
	for kind := range search.NumCutoffKinds {
		cells[kind] = c[kind][slot]
		cells[search.NumCutoffKinds] += c[kind][slot]
	}
	return cells
}

func totals(c *search.Cutoffs) (uint64, uint64) {
	var all uint64
	for slot := range search.CutoffSlots {
		all += column(c, slot)[search.NumCutoffKinds]
	}
	var quiet uint64
	for _, n := range c[search.QuietCutoff] {
		quiet += n
	}
	return all, quiet
}

func moveLabel(slot int) string {
	label := strconv.Itoa(slot + 1)
	if slot == search.CutoffSlots-1 {
		return label + "+"
	}
	return label
}

func share(part, whole uint64) string {
	if whole == 0 {
		return "-"
	}
	return strconv.FormatFloat(percent*float64(part)/float64(whole), 'f', 2, 64) + "%"
}
