package relabel

import (
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/search"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

var (
	ErrUnlabelled = errors.New("want a labelled run, one with a soft node limit")
	ErrLimits     = errors.New("want a soft node limit above 0 and below the hard one")
)

type Item struct {
	Position board.Position
	Board    netdata.BulletBoard
}

func ItemOf(r *netdata.Record) Item {
	return Item{Position: *r.Position, Board: netdata.BulletBoardOf(r)}
}

type Relabeller struct {
	Counts    Counts
	limits    search.Limits
	searchers []*search.Searcher
	results   []search.Result
}

func New(r *selfplay.Recipe, nodes, softNodes uint64, workers int) (*Relabeller, error) {
	if !r.Labelled() {
		return nil, ErrUnlabelled
	}
	if softNodes == 0 || softNodes >= nodes {
		return nil, ErrLimits
	}
	rl := &Relabeller{
		limits:    search.Limits{Depth: search.MaxPly, Nodes: nodes, SoftNodes: softNodes},
		searchers: make([]*search.Searcher, workers),
	}
	for i := range rl.searchers {
		rl.searchers[i] = search.NewSearcher(func(search.Info) {}, time.Now, r.HashMB)
	}
	return rl, nil
}

func (rl *Relabeller) Relabel(items []Item, keep func(original, relabelled *netdata.BulletBoard)) {
	rl.search(items)
	for i := range items {
		got := &rl.results[i]
		rl.Counts.add(got)
		verdict := netdata.LabelVerdict(got.Score, got.Interrupted)
		rl.Counts.Verdicts[verdict]++
		if verdict != netdata.Passed {
			continue
		}
		relabelled := items[i].Board
		relabelled.Score = int16(got.Score)
		keep(&items[i].Board, &relabelled)
	}
}

func (rl *Relabeller) Results(items []Item) []search.Result {
	rl.search(items)
	return rl.results
}

func (rl *Relabeller) search(items []Item) {
	rl.results = slices.Grow(rl.results[:0], len(items))[:len(items)]
	next := make(chan int)
	var wg sync.WaitGroup
	for _, searcher := range rl.searchers {
		wg.Go(func() {
			for i := range next {
				position := items[i].Position
				searcher.NewGame()
				rl.results[i] = searcher.Search(&position, &rl.limits)
			}
		})
	}
	for i := range items {
		next <- i
	}
	close(next)
	wg.Wait()
}
