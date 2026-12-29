package selfplay

import (
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

const (
	FirstForkPly   = 16
	LastForkPly    = 30
	BranchPlies    = 2
	MaxBranchDraws = 10
	RateScale      = 10_000
	MaxBranchRate  = 2 * RateScale
	branchSalt     = 0x6272616e63682d73
	forksPerBranch = 2
)

var (
	BranchKinds = [...]startkinds.Kind{startkinds.Attacking, startkinds.Locked}
	kindLetters = [startkinds.NumKinds]string{
		startkinds.Ordinary: "", startkinds.Attacking: "a", startkinds.Locked: "l",
	}
)

type plannedBranch struct {
	kind  startkinds.Kind
	forks []int
}

func (b *plannedBranch) allows(kind startkinds.Kind, fork, starts int) bool {
	slot := slices.Index(b.forks, fork)
	return b.kind == kind && slot >= 0 && (starts-1)/MaxBranchDraws == slot
}

func QualifyingPlies(moves []chess.Move) [startkinds.NumKinds][]int {
	var plies [startkinds.NumKinds][]int
	p := board.StartPosition()
	for ply, m := range moves[:min(len(moves), LastForkPly+1)] {
		if ply >= FirstForkPly {
			kind := startkinds.KindOf(&p)
			plies[kind] = append(plies[kind], ply)
		}
		p.Make(m)
	}
	return plies
}

func (r *Recipe) branchPlan(parent *Game) ([]plannedBranch, chess.SplitMix) {
	source := chess.NumberedSplitMix(r.Seed^branchSalt, parent.Number)
	qualifying := QualifyingPlies(parent.Moves)
	var plan []plannedBranch
	for _, kind := range BranchKinds {
		plan = r.planKind(plan, kind, qualifying[kind], &source)
	}
	return plan, source
}

func (r *Recipe) planKind(
	plan []plannedBranch, kind startkinds.Kind, plies []int, source *chess.SplitMix,
) []plannedBranch {
	rate := r.BranchRates[kind]
	wanted := [2]bool{source.Below(RateScale) < min(rate, RateScale), source.Below(RateScale) < rate-RateScale}
	free := slices.Clone(plies)
	for _, branch := range wanted {
		if !branch || len(free) == 0 {
			continue
		}
		i := source.Below(len(free))
		forks := slices.Clone(free[i:min(i+forksPerBranch, len(free))])
		plan = append(plan, plannedBranch{kind: kind, forks: forks})
		free = slices.Delete(free, i, i+len(forks))
	}
	return plan
}

func (pl *player) playBranches(r *Recipe, parent *Game) []Game {
	plan, source := r.branchPlan(parent)
	var branches []Game
	for i := range plan {
		if g, ok := pl.playBranch(r, parent, &plan[i], &source); ok {
			branches = append(branches, g)
		}
	}
	return branches
}

func (pl *player) playBranch(r *Recipe, parent *Game, b *plannedBranch, source *chess.SplitMix) (Game, bool) {
	g := Game{Number: parent.Number, Kind: b.kind}
	for _, fork := range b.forks {
		for range MaxBranchDraws {
			g.Starts++
			moves, p, ok := randomPlies(parent.Moves[:fork], BranchPlies, source)
			if ok && pl.balanced(&p, r) {
				g.Fork, g.Moves = fork, moves
				pl.playOut(r, &g, &p)
				return g, true
			}
		}
	}
	return g, false
}
