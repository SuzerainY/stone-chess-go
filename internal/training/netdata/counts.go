package netdata

import (
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

type Counts struct {
	Games      [selfplay.NumEndings]int
	Verdicts   [NumVerdicts]int
	InTraining int
	Duplicates int
	Kept       [selfplay.NumEndings]int
	Repetition int
	Phases     [eval.MaxPhase + 1]int
	HeldOutFor [NumImbalances + 1]int
}

func (c *Counts) Text() string {
	var b strings.Builder
	for e := range selfplay.NumEndings {
		fmt.Fprintf(&b, "games %v %d\n", e, c.Games[e])
	}
	for v := range NumVerdicts {
		fmt.Fprintf(&b, "%v %d\n", v, c.Verdicts[v])
	}
	fmt.Fprintf(&b, "in-training %d\nduplicates %d\n", c.InTraining, c.Duplicates)
	for e := range selfplay.NumEndings {
		fmt.Fprintf(&b, "kept %v %d\n", e, c.Kept[e])
	}
	fmt.Fprintf(&b, "repetition %d\n", c.Repetition)
	for phase, n := range c.Phases {
		fmt.Fprintf(&b, "phase %d %d\n", phase, n)
	}
	for i := range NumImbalances {
		fmt.Fprintf(&b, "held-out-for %v %d\n", i, c.HeldOutFor[i])
	}
	return b.String()
}
