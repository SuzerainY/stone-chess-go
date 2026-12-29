package netdata

import (
	"errors"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	PerGame      = 30
	MinPlyGap    = 2
	samplingSalt = 0x6e65742d64726177
	bookGroupTag = 1 << 63
	kindShift    = 32
)

var (
	ErrUnlabelled = errors.New("want a labelled run, one with a soft node limit")
	keyBySide     = [chess.NumColors]func(*board.Position) uint64{
		chess.White: (*board.Position).Key,
		chess.Black: (*board.Position).FlippedKey,
	}
	openingFloors = [2]int{0, OpeningPlies}
)

type Record struct {
	Position *board.Position
	Ply      int
	Label    selfplay.Label
	Result   selfplay.Result
	Ending   selfplay.Ending
}

type candidate struct {
	ply int
	key uint64
}

type Selector struct {
	set        Set
	seed       uint64
	recipe     selfplay.Recipe
	kept       *keySet
	refused    *keySet
	position   board.Position
	candidates []candidate
	taken      []bool
	Counts     Counts
}

func NewSelector(r *selfplay.Recipe) (*Selector, error) {
	if !r.Labelled() {
		return nil, ErrUnlabelled
	}
	return &Selector{set: Train, seed: r.Seed ^ samplingSalt, recipe: *r, kept: newKeySet(), refused: newKeySet()}, nil
}

func (s *Selector) Validation() *Selector {
	return &Selector{set: Validation, seed: s.seed, recipe: s.recipe, kept: newKeySet(), refused: s.kept}
}

func (s *Selector) Select(g *selfplay.Game, keep func(*Record)) {
	set, heldOutFor := s.setOf(g)
	if set != s.set {
		return
	}
	s.Counts.HeldOutFor[heldOutFor]++
	s.Counts.Games[g.Ending]++
	if g.Result() == selfplay.NoResult {
		return
	}
	s.judge(g)
	s.draw(s.sourceOf(g), len(g.Moves))
	s.replay(g, keep)
}

func (s *Selector) Kept(p *board.Position) bool {
	return s.kept.has(keyBySide[p.Side()](p))
}

func (s *Selector) HeldOut(g *selfplay.Game) bool {
	set, _ := s.setOf(g)
	return set == Validation
}

func (s *Selector) setOf(g *selfplay.Game) (Set, Imbalance) {
	group := s.groupOf(g)
	if SetOf(group) == Validation {
		return Validation, NoImbalance
	}
	i := s.heldOutImbalance(g, group)
	return setByHeldOut[indicator(i != NoImbalance)], i
}

func (s *Selector) groupOf(g *selfplay.Game) uint64 {
	line, _, fromBook := s.recipe.BookStart(g.Number)
	return [2]uint64{g.Number, bookGroupTag | uint64(line)}[indicator(fromBook)]
}

func (s *Selector) firstPly(g *selfplay.Game) int {
	_, _, fromBook := s.recipe.BookStart(g.Number)
	standard := !fromBook && !s.recipe.Attacking(g.Number)
	return min(max(openingFloors[indicator(standard)], g.Prefix()), len(g.Moves))
}

func (s *Selector) sourceOf(g *selfplay.Game) chess.SplitMix {
	return chess.NumberedSplitMix(s.seed^uint64(g.Kind)<<kindShift^uint64(g.Fork), g.Number)
}

func (s *Selector) judge(g *selfplay.Game) {
	first, prefix := s.firstPly(g), g.Prefix()
	s.Counts.Verdicts[Opening] += first
	s.candidates = s.candidates[:0]
	s.position = board.StartPosition()
	for _, m := range g.Moves[:first] {
		s.position.Make(m)
	}
	for i, m := range g.Moves[first:] {
		ply := first + i
		label := &g.Labels[ply-prefix]
		verdict := verdictOf(&played{position: &s.position, move: m, score: label.Score, cut: label.Cut})
		s.Counts.Verdicts[verdict]++
		if verdict == Passed {
			s.consider(ply)
		}
		s.position.Make(m)
	}
}

func (s *Selector) consider(ply int) {
	key := keyBySide[s.position.Side()](&s.position)
	switch {
	case s.refused.has(key):
		s.Counts.InTraining++
	case s.kept.has(key):
		s.Counts.Duplicates++
	default:
		s.candidates = append(s.candidates, candidate{ply: ply, key: key})
	}
}

func (s *Selector) draw(source chess.SplitMix, plies int) {
	for i := len(s.candidates) - 1; i > 0; i-- {
		j := source.Below(i + 1)
		s.candidates[i], s.candidates[j] = s.candidates[j], s.candidates[i]
	}
	s.taken = slices.Grow(s.taken[:0], plies+2*MinPlyGap)[:plies+2*MinPlyGap]
	clear(s.taken)
	drawn := 0
	for _, c := range s.candidates {
		if drawn == PerGame {
			return
		}
		if s.nearTaken(c.ply) {
			continue
		}
		if !s.kept.insert(c.key) {
			s.Counts.Duplicates++
			continue
		}
		s.taken[c.ply+MinPlyGap] = true
		drawn++
	}
}

func (s *Selector) nearTaken(ply int) bool {
	return slices.Contains(s.taken[ply+1:ply+2*MinPlyGap], true)
}

func (s *Selector) replay(g *selfplay.Game, keep func(*Record)) {
	prefix := g.Prefix()
	record := Record{Position: &s.position, Result: g.Result(), Ending: g.Ending}
	s.position = board.StartPosition()
	for ply, m := range g.Moves {
		if s.taken[ply+MinPlyGap] {
			record.Ply = ply
			record.Label = g.Labels[ply-prefix]
			s.count(&record)
			keep(&record)
		}
		s.position.Make(m)
	}
}

func (s *Selector) count(r *Record) {
	s.Counts.Kept[r.Ending]++
	s.Counts.Repetition += indicator(r.Label.Repetition)
	s.Counts.Phases[eval.Phase(r.Position)]++
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
