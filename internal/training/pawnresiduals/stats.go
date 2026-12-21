package pawnresiduals

import (
	"math"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

type Tally struct {
	WeightedSum, Weight float64
	Count               int
}

func (t *Tally) add(residual, weight float64) {
	t.WeightedSum += weight * residual
	t.Weight += weight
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

type Stats struct {
	Showing [NumPatterns]Tally
	Lines   int
}

var signFromSide = [chess.NumColors]int{1, -1}

func Expected(score int, k float64) float64 {
	return 1 / (1 + math.Exp(-k*float64(score)))
}

func (s *Stats) AddPosition(p *board.Position, whiteResult, k float64) {
	score := eval.Evaluate(p)
	results := [chess.NumColors]float64{whiteResult, 1 - whiteResult}
	s.Lines++
	for pattern, shows := range Judge(p) {
		if !shows.Shown {
			continue
		}
		expected := Expected(score*signFromSide[shows.Side^p.Side()], k)
		s.Showing[pattern].add(results[shows.Side]-expected, expected*(1-expected))
	}
}

func (s *Stats) Merge(o *Stats) {
	for p := range s.Showing {
		s.Showing[p].merge(o.Showing[p])
	}
	s.Lines += o.Lines
}
