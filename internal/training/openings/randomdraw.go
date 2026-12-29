package openings

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

func drawFrom[T any](source *chess.SplitMix, choices []T) T {
	return choices[source.Below(len(choices))]
}
