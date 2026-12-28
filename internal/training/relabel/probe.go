package relabel

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
	"github.com/SuzerainY/stone-chess-go/internal/search"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

var ErrNotReproduced = errors.New("a search at the run's own limits did not give the run's label and move")

type Probe struct {
	Position board.Position
	Label    selfplay.Label
	Move     chess.Move
}

type Step struct {
	Depth int
	Score int
	Best  chess.Move
}

type Signals struct {
	Last       Step
	Previous   Step
	Nodes      uint64
	Static     int
	LegalMoves int
	Men        int
}

type depthLog struct {
	last, previous Step
}

func (d *depthLog) report(info search.Info) {
	step := Step{Depth: info.Depth, Score: info.Score}
	if len(info.PV) > 0 {
		step.Best = info.PV[0]
	}
	d.previous, d.last = d.last, step
}

type probeWorker struct {
	searcher *search.Searcher
	depths   depthLog
}

type Prober struct {
	limits   search.Limits
	workers  []*probeWorker
	signals  []Signals
	failures []error
}

func NewProber(r *selfplay.Recipe, workers int) (*Prober, error) {
	if !r.Labelled() {
		return nil, ErrUnlabelled
	}
	pr := &Prober{
		limits:  search.Limits{Depth: search.MaxPly, Nodes: r.Nodes, SoftNodes: r.SoftNodes},
		workers: make([]*probeWorker, workers),
	}
	for i := range pr.workers {
		w := &probeWorker{}
		w.searcher = search.NewSearcher(w.depths.report, time.Now, r.HashMB)
		pr.workers[i] = w
	}
	return pr, nil
}

func (pr *Prober) Probe(probes []Probe) ([]Signals, error) {
	pr.signals = slices.Grow(pr.signals[:0], len(probes))[:len(probes)]
	pr.failures = slices.Grow(pr.failures[:0], len(probes))[:len(probes)]
	next := make(chan int)
	var wg sync.WaitGroup
	for _, w := range pr.workers {
		wg.Go(func() {
			for i := range next {
				pr.signals[i], pr.failures[i] = w.probe(&probes[i], &pr.limits)
			}
		})
	}
	for i := range probes {
		next <- i
	}
	close(next)
	wg.Wait()
	for _, err := range pr.failures {
		if err != nil {
			return nil, err
		}
	}
	return pr.signals, nil
}

func (w *probeWorker) probe(p *Probe, limits *search.Limits) (Signals, error) {
	position := p.Position
	w.searcher.NewGame()
	w.depths = depthLog{}
	got := w.searcher.Search(&position, limits)
	if !reproduces(&got, &w.depths.last, p) {
		return Signals{}, fmt.Errorf("%w: %s: searched %v at depth %d, score %d, cut %v; the run played %v, %+v",
			ErrNotReproduced, p.Position.FEN(), got.Best, got.Depth, got.Score, got.Interrupted, p.Move, p.Label)
	}
	return signalsOf(&p.Position, &w.depths, got.Nodes), nil
}

func reproduces(got *search.Result, last *Step, p *Probe) bool {
	return got.Score == p.Label.Score && got.Depth == p.Label.Depth && got.Interrupted == p.Label.Cut &&
		got.Best == p.Move && *last == Step{Depth: got.Depth, Score: got.Score, Best: got.Best}
}

func signalsOf(p *board.Position, d *depthLog, nodes uint64) Signals {
	var legal board.MoveList
	p.GenerateLegal(&legal)
	men := 0
	for pc := range chess.NoPiece {
		men += p.Pieces(pc).Count()
	}
	return Signals{
		Last: d.last, Previous: d.previous, Nodes: nodes, Static: eval.Evaluate(p),
		LegalMoves: legal.Len(), Men: men,
	}
}

func Sampled(seed uint64, index, oneIn int) bool {
	source := chess.NumberedSplitMix(seed, uint64(index))
	return source.Below(oneIn) == 0
}

func SampleCount(seed uint64, records, oneIn int) int {
	count := 0
	for index := range records {
		if Sampled(seed, index, oneIn) {
			count++
		}
	}
	return count
}
