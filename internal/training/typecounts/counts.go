package typecounts

import "github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"

type Counts struct {
	Positions uint64
	Types     [positiontypes.NumTags]uint64
	Pairs     [positiontypes.NumTags][positiontypes.NumTags]uint64
	Steps     [positiontypes.NumSteps]uint64
}

func (c *Counts) Add(s positiontypes.Set, held *[positiontypes.NumSteps]bool) {
	c.Positions++
	for i, h := range held {
		c.Steps[i] += uint64(indicator(h))
	}
	for a := range positiontypes.NumTags {
		if !s.Has(a) {
			continue
		}
		c.Types[a]++
		for b := a + 1; b < positiontypes.NumTags; b++ {
			c.Pairs[a][b] += uint64(indicator(s.Has(b)))
		}
	}
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
