package netdata

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	HeldOutOneIn = 100
	heldOutSalt  = 0x6e65742d686f6c64
)

type Set uint8

const (
	Train Set = iota
	Validation
	NumSets
)

var (
	setTexts     = [NumSets]string{"train", "validation"}
	setByDraw    = [2]Set{Validation, Train}
	setByHeldOut = [2]Set{Train, Validation}
)

func (s Set) String() string {
	return setTexts[s]
}

func SetOf(group uint64) Set {
	source := chess.NumberedSplitMix(heldOutSalt, group)
	return setByDraw[min(source.Below(HeldOutOneIn), 1)]
}
