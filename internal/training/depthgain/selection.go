package depthgain

import (
	"cmp"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

type Status uint8

const (
	Chosen Status = iota
	NotAboveMargin
	BeyondCoverage
	TooRare
	NotSeparable
	NoMeanGain
	NumStatuses
)

const (
	marginShare        = 0.2
	minShare           = 0.005
	maxShareOfCells    = 0.5
	maxCoverage        = 0.25
	minTrainedCoverage = 0.05
)

var rankedStatuses = [2][2]Status{{NotAboveMargin, NotAboveMargin}, {Chosen, BeyondCoverage}}

var statusNames = [NumStatuses]string{
	Chosen: "chosen", NotAboveMargin: "not above the margin", BeyondCoverage: "beyond 25% coverage",
	TooRare: "too rare", NotSeparable: "not separable", NoMeanGain: "not judged: no mean gain",
}

func (s Status) String() string {
	return statusNames[s]
}

type Ranking struct {
	Tag                  positiontypes.Tag
	Positions, Gain      float64
	Beyond, ShareOfCells float64
	Rank                 int
	Status               Status
	eligible             bool
}

func newRanking(t positiontypes.Tag, e estimate, positions float64) Ranking {
	f := Ranking{Tag: t, Positions: e.n, Gain: e.gain, Beyond: e.beyond, ShareOfCells: e.share}
	switch {
	case e.n < minShare*positions:
		f.Status = TooRare
	case e.share > maxShareOfCells:
		f.Status = NotSeparable
	default:
		f.eligible = true
	}
	return f
}

func covered(h *halfTally, types positiontypes.Set) float64 {
	n := 0
	for s, count := range h.specific {
		n += count * indicator(s&types != 0)
	}
	return float64(n)
}

func choose(rankings []Ranking, h *halfTally, positions, margin float64) []positiontypes.Tag {
	ranked := make([]*Ranking, 0, len(rankings))
	for i := range rankings {
		if rankings[i].eligible {
			ranked = append(ranked, &rankings[i])
		}
	}
	slices.SortStableFunc(ranked, func(a, b *Ranking) int { return cmp.Compare(b.Beyond, a.Beyond) })
	var chosen []positiontypes.Tag
	full := false
	for i, f := range ranked {
		f.Rank = i + 1
		full = full || covered(h, setOf(chosen)|positiontypes.Set(1)<<f.Tag) > maxCoverage*positions
		f.Status = statusOf(f.Beyond > margin, full)
		if f.Status == Chosen {
			chosen = append(chosen, f.Tag)
		}
	}
	return chosen
}

func setOf(tags []positiontypes.Tag) positiontypes.Set {
	var s positiontypes.Set
	for _, t := range tags {
		s |= positiontypes.Set(1) << t
	}
	return s
}

func statusOf(aboveMargin, full bool) Status {
	return rankedStatuses[indicator(aboveMargin)][indicator(full)]
}
