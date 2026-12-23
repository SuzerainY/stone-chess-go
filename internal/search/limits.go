package search

import (
	"cmp"
	"math"
)

const NoNodeLimit = math.MaxUint64

type Limits struct {
	Depth     int
	Nodes     uint64
	SoftNodes uint64
	Time      TimeControl
}

func (l *Limits) softNodes() uint64 {
	return cmp.Or(l.SoftNodes, NoNodeLimit)
}
