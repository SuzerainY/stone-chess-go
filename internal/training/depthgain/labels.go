package depthgain

import (
	"math"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const winChanceScale = 145

type Labels struct {
	Shallow, Deep int
	Outcome       netdata.Outcome
}

type Position struct {
	Game   uint64
	Tags   positiontags.Set
	Labels Labels
	Swing  float64
}

func WinChance(score int) float64 {
	return 1 / (1 + math.Exp(-float64(score)/winChanceScale))
}

func labelError(score int, result float64) float64 {
	gap := WinChance(score) - result
	return gap * gap
}

func (l Labels) result() float64 {
	return float64(l.Outcome) / float64(netdata.Win)
}

func (l Labels) gain() float64 {
	r := l.result()
	return labelError(l.Shallow, r) - labelError(l.Deep, r)
}

func (l Labels) change() float64 {
	return math.Abs(WinChance(l.Deep) - WinChance(l.Shallow))
}

func Swing(shallow int, after []selfplay.Label) float64 {
	if len(after) == 0 {
		return 0
	}
	next := min(max(after[0].Score, -netdata.ScoreLimit), netdata.ScoreLimit)
	return math.Abs(WinChance(shallow) - WinChance(-next))
}
