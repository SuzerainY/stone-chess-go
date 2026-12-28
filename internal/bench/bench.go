package bench

import (
	"fmt"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

const Depth = 9

type Result struct {
	Nodes      uint64
	Elapsed    time.Duration
	Cutoffs    search.Cutoffs
	Researches search.Researches
	Reductions search.Reductions
	Prunings   search.Prunings
	Widenings  search.Widenings
	Extended   uint64
}

func Run(hashMB int) (Result, error) {
	boards, err := parsePositions()
	if err != nil {
		return Result{}, err
	}
	s := search.NewSearcher(ignoreInfo, time.Now, hashMB)
	limits := search.Limits{Depth: Depth, Nodes: search.NoNodeLimit}
	var result Result
	start := time.Now()
	for i := range boards {
		s.NewGame()
		result.Nodes += s.Search(&boards[i], &limits).Nodes
		result.addCounts(s)
	}
	result.Elapsed = time.Since(start)
	return result, nil
}

func (r *Result) addCounts(s *search.Searcher) {
	cutoffs, researches, reductions := s.Cutoffs(), s.Researches(), s.Reductions()
	prunings, widenings := s.Prunings(), s.Widenings()
	r.Cutoffs.Add(&cutoffs)
	r.Researches.Add(&researches)
	r.Reductions.Add(&reductions)
	r.Prunings.Add(&prunings)
	r.Widenings.Add(&widenings)
	r.Extended += s.Extended()
}

func ignoreInfo(search.Info) {}

func parsePositions() ([]board.Position, error) {
	boards := make([]board.Position, len(positions))
	for i, pos := range &positions {
		p, err := board.ParseFEN(pos.fen)
		if err != nil {
			return nil, fmt.Errorf("bench position %s: %w", pos.label, err)
		}
		boards[i] = p
	}
	return boards, nil
}

func (r *Result) NPS() uint64 {
	return uint64(float64(r.Nodes) / max(r.Elapsed, time.Nanosecond).Seconds())
}

func (r *Result) String() string {
	return fmt.Sprintf("%d nodes %d nps", r.Nodes, r.NPS())
}
