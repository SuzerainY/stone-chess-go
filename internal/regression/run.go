package regression

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	searchNodes = 5_000_000
	closeWait   = 10 * time.Second
)

var (
	errEngineMove  = errors.New("engine's bestmove is not a legal move")
	errEngineDepth = errors.New("engine reported no scored depth before its bestmove")
)

type Result struct {
	entry  *Entry
	played chess.Move
	depth  int
}

func (r Result) solved() bool {
	return r.entry.solvedBy(r.played)
}

func Run(ctx context.Context, enginePath string, suite []Entry) ([]Result, error) {
	e, err := uciclient.Start(ctx, enginePath)
	if err != nil {
		return nil, fmt.Errorf("engine: %w", err)
	}
	results, err := searchSuite(ctx, e, suite)
	if err := errors.Join(err, closeEngine(ctx, e)); err != nil {
		return nil, err
	}
	return results, nil
}

func searchSuite(ctx context.Context, e *uciclient.Engine, suite []Entry) ([]Result, error) {
	results := make([]Result, len(suite))
	for i := range suite {
		r, err := searchEntry(ctx, e, &suite[i])
		if err != nil {
			return nil, fmt.Errorf("entry %q: %w", suite[i].id, err)
		}
		results[i] = r
	}
	return results, nil
}

func searchEntry(ctx context.Context, e *uciclient.Engine, entry *Entry) (Result, error) {
	if err := e.NewGame(ctx); err != nil {
		return Result{}, err
	}
	r, err := e.Search(ctx, uciclient.Position{FEN: entry.position.FEN()}, uciclient.Nodes(searchNodes))
	if err != nil {
		return Result{}, err
	}
	played, err := notation.ParseUCI(&entry.position, r.BestMove)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %w", errEngineMove, err)
	}
	if len(r.Lines) == 0 {
		return Result{}, errEngineDepth
	}
	return Result{entry: entry, played: played, depth: r.Lines[0].Depth}, nil
}

func closeEngine(ctx context.Context, e *uciclient.Engine) error {
	closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeWait)
	defer cancel()
	return e.Close(closeCtx)
}
