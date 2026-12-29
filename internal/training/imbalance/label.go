package imbalance

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	threadsOption = "Threads"
	oneThread     = "1"
	showWDLOption = "UCI_ShowWDL"
	closeWait     = 10 * time.Second
)

var (
	ErrNoWDL       = errors.New("the engine gave no win, draw and loss chances")
	ErrNotBaseline = errors.New("not the baseline evaluation, v1.0.0's")
	ErrLabelled    = errors.New("the probe file is labelled already")
)

type Labeller struct {
	Path  string
	Nodes uint64
	Jobs  int
}

func (l *Labeller) Label(ctx context.Context, f *File, evaluation string, baseline Evaluator) error {
	if evaluation != BaselineEvaluation {
		return fmt.Errorf("%w: %s", ErrNotBaseline, evaluation)
	}
	if f.Labelled() {
		return ErrLabelled
	}
	if err := l.search(ctx, f.Positions); err != nil {
		return err
	}
	for i := range f.Positions {
		p := &f.Positions[i]
		b, err := board.ParseFEN(p.FEN)
		if err != nil {
			return fmt.Errorf("%s: %w", p.FEN, err)
		}
		p.Baseline = baseline(&b)
	}
	f.Evaluation = evaluation
	return nil
}

func (l *Labeller) search(ctx context.Context, positions []Position) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	work := make(chan int, len(positions))
	for i := range positions {
		work <- i
	}
	close(work)
	var wg sync.WaitGroup
	for range min(l.Jobs, len(positions)) {
		wg.Go(func() {
			if err := l.runJob(ctx, positions, work); err != nil {
				cancel(err)
			}
		})
	}
	wg.Wait()
	return context.Cause(ctx)
}

func (l *Labeller) runJob(ctx context.Context, positions []Position, work <-chan int) error {
	e, err := uciclient.Start(ctx, l.Path)
	if err != nil {
		return fmt.Errorf("start %s: %w", l.Path, err)
	}
	labelled := l.labelAll(ctx, e, positions, work)
	closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeWait)
	defer cancel()
	return errors.Join(labelled, e.Close(closeCtx))
}

func (l *Labeller) labelAll(ctx context.Context, e *uciclient.Engine, positions []Position, work <-chan int) error {
	for _, option := range [...][2]string{{threadsOption, oneThread}, {showWDLOption, "true"}} {
		if err := e.SetOption(ctx, option[0], option[1]); err != nil {
			return fmt.Errorf("set %s: %w", option[0], err)
		}
	}
	for i := range work {
		if err := l.label(ctx, e, &positions[i]); err != nil {
			return err
		}
	}
	return nil
}

func (l *Labeller) label(ctx context.Context, e *uciclient.Engine, p *Position) error {
	if err := e.NewGame(ctx); err != nil {
		return fmt.Errorf("%s: %w", p.FEN, err)
	}
	result, err := e.Search(ctx, uciclient.Position{FEN: p.FEN}, uciclient.Nodes(l.Nodes))
	if err != nil {
		return fmt.Errorf("%s: %w", p.FEN, err)
	}
	if len(result.Lines) == 0 || !result.Lines[0].HasWDL || !validWDL(result.Lines[0].WDL) {
		return fmt.Errorf("%s: %w", p.FEN, ErrNoWDL)
	}
	p.WDL = result.Lines[0].WDL
	return nil
}
