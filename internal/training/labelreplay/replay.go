package labelreplay

import (
	"errors"
	"sync"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	FinishNodes = 2_000_000
	MovedScore  = 50
)

var (
	ErrUnlabelled    = errors.New("want a labelled run, one with a soft node limit")
	ErrNotReproduced = errors.New("a label's search gave another result than the run's")
)

type Replayer struct {
	Report  Report
	plan    *Plan
	label   search.Limits
	finish  search.Limits
	hashMB  int
	workers int
	tasks   []task
}

type outcome struct {
	reproduced  bool
	nodes       uint64
	finished    bool
	moved       bool
	changed     bool
	searchMate  side
	finishNodes uint64
}

func NewReplayer(r *selfplay.Recipe, plan *Plan, workers int) (*Replayer, error) {
	if !r.Labelled() {
		return nil, ErrUnlabelled
	}
	return &Replayer{
		plan:    plan,
		label:   search.Limits{Depth: search.MaxPly, Nodes: r.Nodes, SoftNodes: r.SoftNodes},
		finish:  search.Limits{Depth: search.MaxPly, Nodes: FinishNodes, SoftNodes: r.SoftNodes},
		hashMB:  r.HashMB,
		workers: workers,
	}, nil
}

func (rp *Replayer) Replay(games []selfplay.Game) error {
	rp.tasks = rp.tasks[:0]
	for i := range games {
		rp.tasks = rp.plan.tasksOf(&games[i], rp.tasks)
	}
	outcomes := rp.run()
	for i := range rp.tasks {
		if !outcomes[i].reproduced {
			return ErrNotReproduced
		}
		rp.Report.add(&rp.tasks[i], &outcomes[i])
	}
	return nil
}

func (rp *Replayer) run() []outcome {
	outcomes := make([]outcome, len(rp.tasks))
	next := make(chan int)
	var wg sync.WaitGroup
	for range rp.workers {
		wg.Go(func() {
			searcher := search.NewSearcher(func(search.Info) {}, time.Now, rp.hashMB)
			for i := range next {
				outcomes[i] = rp.replay(searcher, &rp.tasks[i])
			}
		})
	}
	for i := range rp.tasks {
		next <- i
	}
	close(next)
	wg.Wait()
	return outcomes
}

func (rp *Replayer) replay(searcher *search.Searcher, t *task) outcome {
	searcher.NewGame()
	position := t.position
	got := searcher.Search(&position, &rp.label)
	o := outcome{
		reproduced: got.Score == t.label.Score && got.Depth == t.label.Depth && got.Interrupted == t.label.Cut &&
			got.Best == t.best,
		nodes: got.Nodes,
	}
	if !t.cut || !o.reproduced {
		return o
	}
	searcher.NewGame()
	position = t.position
	done := searcher.Search(&position, &rp.finish)
	o.compare(&got, &done)
	return o
}

func (o *outcome) compare(cut, done *search.Result) {
	o.finished, o.finishNodes = !done.Interrupted, done.Nodes
	o.moved = abs(done.Score-cut.Score) > MovedScore
	o.changed = done.Best != cut.Best
	o.searchMate = mateIn(done.Score)
}

func mateIn(score int) side {
	if abs(score) < search.MateBound {
		return noMate
	}
	return mateByParity[indicator(score > 0)]
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
