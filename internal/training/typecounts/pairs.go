package typecounts

import (
	"cmp"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

const (
	MinShared    = 100
	overlapNumer = 1
	overlapDenom = 2
)

type Pair struct {
	A, B      positiontypes.Tag
	WithA     uint64
	WithB     uint64
	Shared    uint64
	Overlap   float64
	Lift      float64
	Printed   bool
	OneFamily bool
}

func (c *Counts) PairTable() []Pair {
	var pairs []Pair
	for a := range positiontypes.NumTags {
		for b := a + 1; b < positiontypes.NumTags; b++ {
			pairs = append(pairs, c.pair(a, b))
		}
	}
	return pairs
}

func (c *Counts) pair(a, b positiontypes.Tag) Pair {
	p := Pair{
		A: a, B: b, WithA: c.Types[a], WithB: c.Types[b], Shared: c.Pairs[a][b],
		OneFamily: positiontypes.Excludes(a, b),
	}
	rarer := min(p.WithA, p.WithB)
	p.Overlap = float64(p.Shared) / float64(rarer)
	p.Lift = float64(p.Shared) * float64(c.Positions) / (float64(p.WithA) * float64(p.WithB))
	p.Printed = !p.OneFamily && p.Shared >= MinShared && overlapDenom*p.Shared >= overlapNumer*rarer
	return p
}

func Printed(pairs []Pair) []Pair {
	printed := slices.DeleteFunc(slices.Clone(pairs), func(p Pair) bool { return !p.Printed })
	slices.SortStableFunc(printed, func(x, y Pair) int { return cmp.Compare(y.Overlap, x.Overlap) })
	return printed
}
