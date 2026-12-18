package positions

import (
	"fmt"
	"strings"
)

type Counts struct {
	Games      int
	Unfinished int
	Verdicts   [NumVerdicts]int
	Repeated   int
	Kept       [NumSets]int
}

func (c *Counts) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "games %d\nunfinished %d\n", c.Games, c.Unfinished)
	for v := range NumVerdicts {
		fmt.Fprintf(&b, "%v %d\n", v, c.Verdicts[v])
	}
	fmt.Fprintf(&b, "repeated %d\n", c.Repeated)
	for set := range NumSets {
		fmt.Fprintf(&b, "%v %d\n", set, c.Kept[set])
	}
	return b.String()
}
