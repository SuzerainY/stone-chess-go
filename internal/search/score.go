package search

const (
	MaxPly    = 128
	Mate      = 32000
	MateBound = Mate - MaxPly
	Infinity  = Mate + 1
	Draw      = 0
)

func MateIn(score int) (int, bool) {
	if score >= MateBound {
		return (Mate - score + 1) / 2, true
	}
	if score <= -MateBound {
		return -(Mate + score) / 2, true
	}
	return 0, false
}
