package typeexamples

import (
	"cmp"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagcorpus"
)

const Slots = 5

type Candidate struct {
	Key       uint64
	Record    uint64
	Game      uint64
	GameID    string
	Ply       int
	FEN       string
	Moves     []chess.Move
	Types     positiontypes.Set
	Instances int
	Others    int
	Proof     positiontypes.Proof
	branches  branches
}

type pool struct {
	seed  uint64
	picks []Candidate
}

func newPool(seedText string) pool {
	return pool{seed: tagcorpus.SeedOf(seedText)}
}

func (pl *pool) key(record uint64) uint64 {
	return tagcorpus.KeyOf(pl.seed, record)
}

func (pl *pool) gameIndex(game uint64) int {
	return slices.IndexFunc(pl.picks, func(c Candidate) bool { return c.Game == game })
}

func (pl *pool) wants(key, game uint64) bool {
	if i := pl.gameIndex(game); i >= 0 {
		return key < pl.picks[i].Key
	}
	return len(pl.picks) < Slots || key < pl.picks[Slots-1].Key
}

func (pl *pool) add(c *Candidate) {
	if i := pl.gameIndex(c.Game); i >= 0 {
		pl.picks[i] = *c
	} else {
		pl.picks = append(pl.picks, *c)
	}
	slices.SortFunc(pl.picks, func(a, b Candidate) int { return cmp.Compare(a.Key, b.Key) })
	pl.picks = pl.picks[:min(len(pl.picks), Slots)]
}

func choose(candidates []Candidate) int {
	best := 0
	for i := range candidates {
		if preferred(&candidates[i], &candidates[best]) < 0 {
			best = i
		}
	}
	return best
}

func preferred(a, b *Candidate) int {
	return cmp.Or(cmp.Compare(a.Instances, b.Instances), cmp.Compare(a.Others, b.Others), cmp.Compare(a.Key, b.Key))
}
