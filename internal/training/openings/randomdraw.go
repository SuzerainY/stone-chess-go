package openings

import (
	"math/bits"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func draftSource(seed, number uint64) chess.SplitMix {
	seeds := chess.SplitMix(seed)
	numbered := chess.SplitMix(seeds.Next() + number)
	return chess.SplitMix(numbered.Next())
}

func drawFrom[T any](source *chess.SplitMix, choices []T) T {
	index, _ := bits.Mul64(source.Next(), uint64(len(choices)))
	return choices[index]
}
