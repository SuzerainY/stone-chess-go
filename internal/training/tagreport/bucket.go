package tagreport

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	Buckets    = 1000
	bucketSalt = 0x7461672d62756b74
	sampleSalt = 0x7461672d736d706c
)

type Sample struct {
	OneIn int
	Seed  uint64
}

func BucketOf(game uint64) int {
	source := chess.NumberedSplitMix(bucketSalt, game)
	return source.Below(Buckets)
}

func (s Sample) Takes(record uint64) bool {
	source := chess.NumberedSplitMix(s.Seed^sampleSalt, record)
	return source.Below(s.OneIn) == 0
}
