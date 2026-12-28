package shelter

import (
	"math"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

type Tally struct {
	Sum   float64
	Count int
}

func (t *Tally) add(residual float64) {
	t.Sum += residual
	t.Count++
}

func (t *Tally) merge(o Tally) {
	t.Sum += o.Sum
	t.Count += o.Count
}

func (t Tally) Mean() float64 {
	return t.Sum / float64(t.Count)
}

type Stats struct {
	Showing    [NumPatterns]Tally
	Without    [NumRulePatterns]Tally
	Population Tally
	Overlaps   [NumRulePatterns][NumRulePatterns]int
	Lines      int
}

var signFromSide = [chess.NumColors]int{1, -1}

func Residual(result float64, score int, k float64) float64 {
	return result - 1/(1+math.Exp(-k*float64(score)))
}

func (s *Stats) AddPosition(p *board.Position, whiteResult, k float64) {
	phase := eval.Phase(p)
	score := eval.Evaluate(p)
	results := [chess.NumColors]float64{whiteResult, 1 - whiteResult}
	s.Lines++
	for d := range chess.Color(chess.NumColors) {
		side := Judge(p, d, phase)
		s.Add(side, Residual(results[d], score*signFromSide[d^p.Side()], k))
	}
}

func (s *Stats) Add(side Side, residual float64) {
	for p := range NumPatterns {
		if side.Shows.Has(p) {
			s.Showing[p].add(residual)
		}
	}
	if side.InPopulation {
		s.addToPopulation(side.Shows, residual)
	}
}

func (s *Stats) addToPopulation(shows Patterns, residual float64) {
	s.Population.add(residual)
	for p := range Pattern(NumRulePatterns) {
		if !shows.Has(p) {
			s.Without[p].add(residual)
		}
		for q := range Pattern(NumRulePatterns) {
			if shows.Has(p) && shows.Has(q) {
				s.Overlaps[p][q]++
			}
		}
	}
}

func (s *Stats) Merge(o *Stats) {
	for p := range s.Showing {
		s.Showing[p].merge(o.Showing[p])
	}
	for p := range s.Without {
		s.Without[p].merge(o.Without[p])
		for q := range s.Overlaps[p] {
			s.Overlaps[p][q] += o.Overlaps[p][q]
		}
	}
	s.Population.merge(o.Population)
	s.Lines += o.Lines
}
