package openings

import "github.com/SuzerainY/stone-chess-go/internal/chess"

func drawFrom[T any](source *chess.SplitMix, choices []T) T {
	return choices[source.Below(len(choices))]
}

func drawUntil[T any](source *chess.SplitMix, choices []T, accepted func(T) bool) T {
	for untried := choices; ; untried = untried[:len(untried)-1] {
		i := source.Below(len(untried))
		if accepted(untried[i]) {
			return untried[i]
		}
		untried[i] = untried[len(untried)-1]
	}
}
