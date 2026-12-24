package labelaudit

import (
	"errors"
	"sync"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/search"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

const (
	FinishNodes = 2_000_000
	MovedScore  = 50
)

var (
	ErrUnlabelled    = errors.New("want a labelled run, one with a soft node limit")
	ErrNotReproduced = errors.New("a label's search gave another result than the run's")
)

type Auditor struct {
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

func NewAuditor(r *selfplay.Recipe, plan *Plan, workers int) (*Auditor, error) {
	if !r.Labelled() {
		return nil, ErrUnlabelled
	}
	return &Auditor{
		plan:    plan,
		label:   search.Limits{Depth: search.MaxPly, Nodes: r.Nodes, SoftNodes: r.SoftNodes},
		finish:  search.Limits{Depth: search.MaxPly, Nodes: FinishNodes, SoftNodes: r.SoftNodes},
		hashMB:  r.HashMB,
		workers: workers,
	}, nil
}

func (a *Auditor) Audit(games []selfplay.Game) error {
	a.tasks = a.tasks[:0]
	for i := range games {
		a.tasks = a.plan.tasksOf(&games[i], a.tasks)
	}
	outcomes := a.run()
	for i := range a.tasks {
		if !outcomes[i].reproduced {
			return ErrNotReproduced
		}
		a.Report.add(&a.tasks[i], &outcomes[i])
	}
	return nil
}

func (a *Auditor) run() []outcome {
	outcomes := make([]outcome, len(a.tasks))
	next := make(chan int)
	var wg sync.WaitGroup
	for range a.workers {
		wg.Go(func() {
			searcher := search.NewSearcher(func(search.Info) {}, time.Now, a.hashMB)
			for i := range next {
				outcomes[i] = a.audit(searcher, &a.tasks[i])
			}
		})
	}
	for i := range a.tasks {
		next <- i
	}
	close(next)
	wg.Wait()
	return outcomes
}

func (a *Auditor) audit(searcher *search.Searcher, t *task) outcome {
	searcher.NewGame()
	position := t.position
	got := searcher.Search(&position, &a.label)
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
	done := searcher.Search(&position, &a.finish)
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
