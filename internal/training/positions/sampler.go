package positions

import (
	"cmp"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	PerGame         = 10
	MinPlyGap       = 2
	HeldOutEvery    = selfplay.HalfBlock
	AfterStartPlies = 2
	samplingSalt    = 0x706f736974696f6e
)

type Set uint8

const (
	Train Set = iota
	HeldOut
	NumSets
)

var (
	setTexts    = [NumSets]string{"train", "held-out"}
	setByNumber = [HeldOutEvery]Set{HeldOut}
)

func (s Set) String() string {
	return setTexts[s]
}

func SetOf(g *selfplay.Game) Set {
	return setByNumber[g.Number%HeldOutEvery]
}

type Labelled struct {
	FEN    string
	Result selfplay.Result
}

func (l *Labelled) Line() string {
	return l.FEN + " " + l.Result.String() + "\n"
}

type Sampler struct {
	seed   uint64
	recipe selfplay.Recipe
	seen   map[string]struct{}
	Counts Counts
}

type candidate struct {
	ply int
	key string
	fen string
}

func NewSampler(r *selfplay.Recipe) *Sampler {
	return &Sampler{seed: r.Seed ^ samplingSalt, recipe: *r, seen: map[string]struct{}{}}
}

func (s *Sampler) Following(r *selfplay.Recipe) *Sampler {
	return &Sampler{seed: r.Seed ^ samplingSalt, recipe: *r, seen: s.seen}
}

func (s *Sampler) firstPly(g *selfplay.Game) int {
	if s.recipe.Attacking(g.Number) {
		return g.Prefix() + AfterStartPlies
	}
	return max(OpeningPlies, g.Prefix())
}

func (s *Sampler) Sample(g *selfplay.Game) []Labelled {
	s.Counts.Games++
	result := g.Result()
	if result == selfplay.NoResult {
		s.Counts.Unfinished++
		return nil
	}
	drawn := s.draw(g.Number, s.candidates(g), len(g.Moves))
	kept := make([]Labelled, len(drawn))
	for i, c := range drawn {
		s.seen[c.key] = struct{}{}
		kept[i] = Labelled{FEN: c.fen, Result: result}
	}
	s.Counts.Kept[SetOf(g)] += len(kept)
	return kept
}

func (s *Sampler) candidates(g *selfplay.Game) []candidate {
	p := board.StartPosition()
	first, prefix := min(s.firstPly(g), len(g.Moves)), g.Prefix()
	for _, m := range g.Moves[:first] {
		p.Make(m)
	}
	var out []candidate
	inGame := map[string]struct{}{}
	for i, m := range g.Moves[first:] {
		ply := first + i
		verdict := verdictOf(&played{position: &p, move: m, score: g.Labels[ply-prefix].Score})
		s.Counts.Verdicts[verdict]++
		if verdict == Passed {
			out = s.appendFresh(out, inGame, ply, &p)
		}
		p.Make(m)
	}
	return out
}

func (s *Sampler) appendFresh(out []candidate, inGame map[string]struct{}, ply int, p *board.Position) []candidate {
	fen := p.FEN()
	key := keyOf(fen, p.Side())
	_, kept := s.seen[key]
	_, earlier := inGame[key]
	if kept || earlier {
		s.Counts.Repeated++
		return out
	}
	inGame[key] = struct{}{}
	return append(out, candidate{ply: ply, key: key, fen: fen})
}

func (s *Sampler) draw(number uint64, candidates []candidate, plies int) []candidate {
	source := chess.NumberedSplitMix(s.seed, number)
	for i := len(candidates) - 1; i > 0; i-- {
		j := source.Below(i + 1)
		candidates[i], candidates[j] = candidates[j], candidates[i]
	}
	taken := make([]bool, plies+MinPlyGap)
	var drawn []candidate
	for _, c := range candidates {
		if len(drawn) == PerGame {
			break
		}
		if slices.Contains(taken[c.ply-MinPlyGap+1:c.ply+MinPlyGap], true) {
			continue
		}
		taken[c.ply] = true
		drawn = append(drawn, c)
	}
	slices.SortFunc(drawn, func(a, b candidate) int { return cmp.Compare(a.ply, b.ply) })
	return drawn
}
