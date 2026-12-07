package search

import (
	"sync/atomic"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	pollMask       = 1024 - 1
	firstPolledPly = 2
)

type Info struct {
	Depth int
	Score int
	Nodes uint64
	PV    []chess.Move
}

type Result struct {
	Best  chess.Move
	Score int
	Depth int
	Nodes uint64
}

type Searcher struct {
	report    func(Info)
	stop      atomic.Bool
	limits    Limits
	nodes     uint64
	polling   bool
	aborted   bool
	generated board.MoveList
	order     [MaxPly]moveOrder
	pv        pvTable
	previous  previousPV
}

func NewSearcher(report func(Info)) *Searcher {
	return &Searcher{report: report}
}

func (s *Searcher) Stop() {
	s.stop.Store(true)
}

func (s *Searcher) Search(p *board.Position, limits Limits) Result {
	s.limits, s.nodes, s.aborted, s.previous.length = limits, 0, false, 0
	var result Result
	for depth := 1; depth <= limits.Depth; depth++ {
		s.polling = depth >= firstPolledPly
		score := s.root(p, depth)
		if s.aborted {
			break
		}
		result = s.complete(depth, score)
	}
	result.Nodes = s.nodes
	s.stop.Store(false)
	return result
}

func (s *Searcher) root(p *board.Position, depth int) int {
	s.nodes++
	s.pv.clear(0)
	return s.moves(p, depth, 0, -Infinity, Infinity, true)
}

func (s *Searcher) complete(depth, score int) Result {
	line := s.pv.line()
	s.previous.keep(line)
	s.report(Info{Depth: depth, Score: score, Nodes: s.nodes, PV: line})
	var best chess.Move
	if len(line) > 0 {
		best = line[0]
	}
	return Result{Best: best, Score: score, Depth: depth}
}

func (s *Searcher) aborting() bool {
	if s.polling && (s.nodes >= s.limits.Nodes || s.nodes&pollMask == 0 && s.stop.Load()) {
		s.aborted = true
	}
	return s.aborted
}
