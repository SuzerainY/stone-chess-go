package residuals

import (
	"math"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

type Tally struct {
	WeightedSum, Weight float64
	Count               int
}

func (t *Tally) add(s sideResidual) {
	t.WeightedSum += s.weight * s.residual
	t.Weight += s.weight
	t.Count++
}

func (t *Tally) merge(o Tally) {
	t.WeightedSum += o.WeightedSum
	t.Weight += o.Weight
	t.Count += o.Count
}

func (t Tally) Mean() float64 {
	return t.WeightedSum / t.Weight
}

type sideResidual struct {
	residual, weight float64
}

type PatternStats struct {
	Showing, Without Tally
	Positions        int
}

func (ps *PatternStats) add(show Showing, sides *[chess.NumColors]sideResidual) {
	if !show.Counted {
		return
	}
	ps.Positions++
	ps.tallyFor(show.Shown).add(sides[show.Side])
	ps.Without.add(sides[show.Side.Other()])
}

func (ps *PatternStats) tallyFor(shown bool) *Tally {
	return [2]*Tally{&ps.Without, &ps.Showing}[oneIfTrue[shown]]
}

func (ps *PatternStats) merge(o *PatternStats) {
	ps.Showing.merge(o.Showing)
	ps.Without.merge(o.Without)
	ps.Positions += o.Positions
}

type Stats struct {
	Patterns [NumPatterns]PatternStats
	Both     [NumPatterns][NumPatterns]int
	Lines    int
}

var (
	signFromSide = [chess.NumColors]int{1, -1}
	oneIfTrue    = map[bool]int{true: 1}
)

func Expected(score int, k float64) float64 {
	return 1 / (1 + math.Exp(-k*float64(score)))
}

func residualsOf(p *board.Position, whiteResult, k float64) [chess.NumColors]sideResidual {
	score := eval.Evaluate(p)
	results := [chess.NumColors]float64{whiteResult, 1 - whiteResult}
	var sides [chess.NumColors]sideResidual
	for c := range chess.Color(chess.NumColors) {
		expected := Expected(score*signFromSide[c^p.Side()], k)
		sides[c] = sideResidual{residual: results[c] - expected, weight: expected * (1 - expected)}
	}
	return sides
}

func (s *Stats) AddPosition(p *board.Position, whiteResult, k float64) {
	sides := residualsOf(p, whiteResult, k)
	shows := Judge(p)
	s.Lines++
	for pattern, show := range shows {
		s.Patterns[pattern].add(show, &sides)
	}
	s.addOverlaps(&shows)
}

func (s *Stats) addOverlaps(shows *[NumPatterns]Showing) {
	for p := range NumPatterns {
		for q := p + 1; q < NumPatterns; q++ {
			s.Both[p][q] += oneIfTrue[shows[p].Shown && shows[q].Shown && shows[p].Side == shows[q].Side]
		}
	}
}

func (s *Stats) Merge(o *Stats) {
	for p := range s.Patterns {
		s.Patterns[p].merge(&o.Patterns[p])
		for q := range s.Both[p] {
			s.Both[p][q] += o.Both[p][q]
		}
	}
	s.Lines += o.Lines
}
