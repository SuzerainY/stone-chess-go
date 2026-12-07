package search

import "math"

const NoNodeLimit = math.MaxUint64

type Limits struct {
	Depth int
	Nodes uint64
	Time  TimeControl
}
