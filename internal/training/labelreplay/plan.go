package labelreplay

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	kindShift = 32
	plyShift  = 12
)

type Plan struct {
	Labels  int
	Cut     int
	Want    int
	WantCut int
	seed    uint64
}

func NewPlan(seed uint64, want, wantCut int) *Plan {
	return &Plan{Want: want, WantCut: wantCut, seed: seed}
}

func (pl *Plan) Count(g *selfplay.Game) {
	for _, l := range g.Labels {
		pl.Labels++
		pl.Cut += indicator(l.Cut)
	}
}

func (pl *Plan) draws(g *selfplay.Game, i int) (bool, bool) {
	source := chess.NumberedSplitMix(pl.seed^uint64(g.Kind)<<kindShift^uint64(g.Fork),
		g.Number<<plyShift|uint64(g.Prefix()+i))
	uniform := source.Below(max(pl.Labels, 1)) < pl.Want
	cut := source.Below(max(pl.Cut, 1)) < pl.WantCut && g.Labels[i].Cut
	return uniform, cut
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
