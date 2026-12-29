package depthgain

import (
	"math/bits"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
)

type Half uint8

const (
	Finding Half = iota
	Confirming
	NumHalves
)

const (
	halfSalt       = 0x6465707468686c66
	phaseBands     = 4
	menBuckets     = 3
	materialLevels = 3
	Cells          = phaseBands * menBuckets * materialLevels
)

var halfNames = [NumHalves]string{Finding: "finding", Confirming: "confirming"}

func (h Half) String() string {
	return halfNames[h]
}

func HalfOf(game uint64) Half {
	source := chess.NumberedSplitMix(halfSalt, game)
	return Half(source.Below(int(NumHalves)))
}

func cellOf(s positiontags.Set) int {
	phase := familyIndex(s, positiontags.PhasePawnEnding, phaseBands)
	men := familyIndex(s, positiontags.Men2To5, menBuckets)
	material := familyIndex(s, positiontags.MaterialLevel, materialLevels)
	return (phase*menBuckets+men)*materialLevels + material
}

func familyIndex(s positiontags.Set, first positiontags.Tag, size int) int {
	return bits.TrailingZeros64(uint64(s>>first) & (1<<size - 1))
}

func specificTags() []positiontags.Tag {
	var tags []positiontags.Tag
	for t := range positiontags.NumTags {
		if (positiontags.Set(1) << t).Specific() != 0 {
			tags = append(tags, t)
		}
	}
	return tags
}
