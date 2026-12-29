package relabel

import (
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
)

type Counts struct {
	Searched int
	Nodes    uint64
	Depths   int
	Verdicts [netdata.NumVerdicts]int
}

func (c *Counts) add(r *search.Result) {
	c.Searched++
	c.Nodes += r.Nodes
	c.Depths += r.Depth
}

func (c *Counts) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "searched %d, kept %d\n", c.Searched, c.Verdicts[netdata.Passed])
	for _, v := range []netdata.Verdict{netdata.Noisy, netdata.MateScore, netdata.BeyondScoreLimit, netdata.Cut} {
		fmt.Fprintf(&b, "left out from both, %v: %d\n", v, c.Verdicts[v])
	}
	if c.Searched > 0 {
		fmt.Fprintf(&b, "mean nodes %.0f, mean depth %.2f\n",
			float64(c.Nodes)/float64(c.Searched), float64(c.Depths)/float64(c.Searched))
	}
	return b.String()
}
