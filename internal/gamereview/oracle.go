package gamereview

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	threadsOption = "Threads"
	hashOption    = "Hash"
	oracleThreads = "1"
	closeWait     = 10 * time.Second
)

var errNoScore = errors.New("oracle gave no exact score")

type Oracle struct {
	Path         string
	Nodes        uint64
	RecheckNodes uint64
	Hash         int
	Jobs         int
	Options      []Option
}

type gameWork func(ctx context.Context, e *uciclient.Engine, o *Oracle, r *review) error

type Option struct {
	Name  string
	Value string
}

func analyse(ctx context.Context, o *Oracle, reviews []review) error {
	return runJobs(ctx, o, reviews, passAndRecheck)
}

func passAndRecheck(ctx context.Context, e *uciclient.Engine, o *Oracle, r *review) error {
	if err := analyseGame(ctx, e, o, r); err != nil {
		return err
	}
	return recheckGame(ctx, e, o, r)
}

func runJobs(ctx context.Context, o *Oracle, reviews []review, work gameWork) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	games := make(chan int, len(reviews))
	for _, i := range longestFirst(reviews) {
		games <- i
	}
	close(games)
	var wg sync.WaitGroup
	for range min(o.Jobs, len(reviews)) {
		wg.Go(func() {
			if err := runJob(ctx, o, reviews, games, work); err != nil {
				cancel(err)
			}
		})
	}
	wg.Wait()
	return context.Cause(ctx)
}

func longestFirst(reviews []review) []int {
	order := make([]int, len(reviews))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(len(reviews[b].moves), len(reviews[a].moves))
	})
	return order
}

func runJob(ctx context.Context, o *Oracle, reviews []review, games <-chan int, work gameWork) (err error) {
	e, err := startOracle(ctx, o)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeEngine(ctx, e)) }()
	for i := range games {
		if ctx.Err() != nil {
			return nil
		}
		if err := work(ctx, e, o, &reviews[i]); err != nil {
			return fmt.Errorf("game %s: %w", reviews[i].id, err)
		}
	}
	return nil
}

func startOracle(ctx context.Context, o *Oracle) (*uciclient.Engine, error) {
	e, err := uciclient.Start(ctx, o.Path)
	if err != nil {
		return nil, fmt.Errorf("oracle: %w", err)
	}
	settings := append([]Option{{threadsOption, oracleThreads}, {hashOption, strconv.Itoa(o.Hash)}}, o.Options...)
	for _, s := range settings {
		if err := e.SetOption(ctx, s.Name, s.Value); err != nil {
			return nil, errors.Join(fmt.Errorf("oracle: %w", err), closeEngine(ctx, e))
		}
	}
	return e, nil
}

func closeEngine(ctx context.Context, e *uciclient.Engine) error {
	closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeWait)
	defer cancel()
	return e.Close(closeCtx)
}

func analyseGame(ctx context.Context, e *uciclient.Engine, o *Oracle, r *review) error {
	if err := startSearch(ctx, e, passLines); err != nil {
		return err
	}
	r.oracle = make([]oracleEval, len(r.moves)+1)
	for k := r.bookPlies; k < len(r.moves); k++ {
		eval, err := searchPosition(ctx, e, r.positionAt(k), r.moves[k].fen, o.Nodes)
		if err != nil {
			return fmt.Errorf("ply %d: %w", k+1, err)
		}
		r.oracle[k] = eval
	}
	return finalEval(ctx, e, r.positionAt(len(r.moves)), o.Nodes, r)
}

func startSearch(ctx context.Context, e *uciclient.Engine, lines string) error {
	if err := e.NewGame(ctx); err != nil {
		return err
	}
	return e.SetOption(ctx, multiPVOption, lines)
}

func (r *review) positionAt(ply int) uciclient.Position {
	played := make([]string, ply)
	for i := range played {
		played[i] = r.moves[i].uci
	}
	return uciclient.Position{FEN: r.startFEN, Moves: played}
}

func finalEval(ctx context.Context, e *uciclient.Engine, pos uciclient.Position, nodes uint64, r *review) error {
	if terminal(&r.state) {
		r.oracle[len(r.moves)] = oracleEval{score: ruleScore(&r.state)}
		return nil
	}
	eval, err := searchPosition(ctx, e, pos, r.final.FEN(), nodes)
	if err != nil {
		return fmt.Errorf("final position: %w", err)
	}
	r.oracle[len(r.moves)] = eval
	return nil
}

func searchPosition(
	ctx context.Context, e *uciclient.Engine, pos uciclient.Position, fen string, nodes uint64,
) (oracleEval, error) {
	result, err := e.Search(ctx, pos, uciclient.Nodes(nodes))
	if err != nil {
		return oracleEval{}, err
	}
	return readResult(fen, &result)
}
