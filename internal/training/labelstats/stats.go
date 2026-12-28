package labelstats

import (
	"errors"
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	percent    = 100
	medianRank = 2
	decileRank = 10
)

var ErrUnlabelled = errors.New("want a labelled run, one with a soft node limit")

type Counts struct {
	Labels     int
	Cut        int
	Repetition int
	Depths     []int
}

type Stats struct {
	Groups  [NumGroups]Counts
	checked []bool
}

func NewStats(r *selfplay.Recipe) (*Stats, error) {
	if !r.Labelled() {
		return nil, ErrUnlabelled
	}
	return &Stats{}, nil
}

func (s *Stats) Add(g *selfplay.Game) {
	s.markChecks(g)
	prefix := g.Prefix()
	p := board.StartPosition()
	for ply, m := range g.Moves {
		if ply >= prefix {
			s.count(&g.Labels[ply-prefix], groupsOf(&p, s.checksAhead(ply)))
		}
		p.Make(m)
	}
}

func (s *Stats) markChecks(g *selfplay.Game) {
	s.checked = append(s.checked[:0], false)
	p := board.StartPosition()
	for _, m := range g.Moves {
		p.Make(m)
		s.checked = append(s.checked, p.InCheck())
	}
}

func (s *Stats) checksAhead(ply int) int {
	n := 0
	for _, checked := range s.checked[ply+1 : min(ply+1+AheadPlies, len(s.checked))] {
		n += indicator(checked)
	}
	return n
}

func (s *Stats) count(l *selfplay.Label, set groupSet) {
	for g := range NumGroups {
		if set&(1<<g) != 0 {
			s.Groups[g].add(l)
		}
	}
}

func (c *Counts) add(l *selfplay.Label) {
	c.Labels++
	c.Cut += indicator(l.Cut)
	c.Repetition += indicator(l.Repetition)
	for len(c.Depths) <= l.Depth {
		c.Depths = append(c.Depths, 0)
	}
	c.Depths[l.Depth]++
}

func (c *Counts) depthAt(rank int) int {
	below := 0
	for depth, n := range c.Depths {
		below += n
		if below*rank >= c.Labels {
			return depth
		}
	}
	return 0
}

func (s *Stats) Text() string {
	var b strings.Builder
	for g := range NumGroups {
		c := &s.Groups[g]
		fmt.Fprintf(&b, "%s: labels %d, cut %d %.2f%%, repetition %d %.2f%%, depth median %d, tenth percentile %d\n",
			g, c.Labels, c.Cut, share(c.Cut, c.Labels), c.Repetition, share(c.Repetition, c.Labels),
			c.depthAt(medianRank), c.depthAt(decileRank))
	}
	return b.String()
}

func share(part, whole int) float64 {
	return percent * float64(part) / float64(max(whole, 1))
}
