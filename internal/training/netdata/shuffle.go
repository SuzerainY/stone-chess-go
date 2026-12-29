package netdata

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

func Shuffle(records [][BulletSize]byte, seed uint64) {
	rng := chess.SplitMix(seed)
	for i := len(records) - 1; i > 0; i-- {
		j := rng.Below(i + 1)
		records[i], records[j] = records[j], records[i]
	}
}
