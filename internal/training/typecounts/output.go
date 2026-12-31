package typecounts

import (
	"fmt"
	"io"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

type Run struct {
	List, Fingerprint, GamesSHA256, Selection, Commit, Program string
	Positions                                                  uint64
}

func WriteRun(w io.Writer, r *Run) error {
	_, err := fmt.Fprintf(w, "list %s\nfingerprint %s\ngames %s\nselection %s\ncommit %s\nprogram %s\npositions %d\n",
		r.List, r.Fingerprint, r.GamesSHA256, r.Selection, r.Commit, r.Program, r.Positions)
	return err
}

func isContext(t positiontypes.Tag) bool {
	return (positiontypes.Set(1) << t).Specific() == 0
}

func WriteTypes(w io.Writer, c *Counts) error {
	var b strings.Builder
	b.WriteString("bit\ttype\tcontext\tpositions\ttotal\tshare\n")
	for t := range positiontypes.NumTags {
		fmt.Fprintf(&b, "%d\t%s\t%t\t%d\t%d\t%.6f\n", t, t, isContext(t), c.Types[t], c.Positions,
			share(c.Types[t], c.Positions))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func WriteSteps(w io.Writer, c *Counts) error {
	var b strings.Builder
	b.WriteString("step\ttype\tclause\tnow\tto\tlooser\tsame type\tpublished\tstepped\ttotal\t" +
		"published share\tstepped share\treason\n")
	steps := positiontypes.Steps()
	for i := range steps {
		s := &steps[i]
		published := c.Types[s.Tag]
		fmt.Fprintf(&b, "%d\t%s\t%s\t%s\t%s\t%t\t%t\t%d\t%d\t%d\t%.6f\t%.6f\t%s\n", i, s.Tag, s.Clause, s.Now, s.To,
			s.Looser(), s.SameType, published, c.Steps[i], c.Positions, share(published, c.Positions),
			share(c.Steps[i], c.Positions), s.Reason)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func share(n, total uint64) float64 {
	return float64(n) / float64(total)
}

func WritePairs(w io.Writer, pairs []Pair, total uint64) error {
	var b strings.Builder
	b.WriteString("a\tb\twith a\twith b\twith both\ttotal\toverlap\tlift\tone family\tprinted\n")
	for i := range pairs {
		p := &pairs[i]
		fmt.Fprintf(&b, "%s\t%s\t%d\t%d\t%d\t%d\t%.4f\t%.3f\t%t\t%t\n", p.A, p.B, p.WithA, p.WithB, p.Shared, total,
			p.Overlap, p.Lift, p.OneFamily, p.Printed)
	}
	_, err := io.WriteString(w, b.String())
	return err
}
