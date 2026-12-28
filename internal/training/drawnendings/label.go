package drawnendings

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/imbalance"
)

const progressEvery = 50

var (
	ErrNotBaseline = errors.New("this build's evaluation is not the baseline, v1.0.0's")
	ErrLabelled    = errors.New("the positions are labelled already")
	ErrShort       = errors.New("a section has fewer draws than its minimum")
)

type Judge func(ctx context.Context, fen string) (Category, error)

type Labeller struct {
	Judge    Judge
	Baseline imbalance.Evaluator
	Progress io.Writer
}

func (l *Labeller) Label(ctx context.Context, f *File, evaluation string) (File, error) {
	if evaluation != imbalance.BaselineEvaluation {
		return File{}, fmt.Errorf("%w: %s", ErrNotBaseline, evaluation)
	}
	if f.Labelled {
		return File{}, ErrLabelled
	}
	out := File{Labelled: true}
	sel := newSelection()
	for i := range f.Positions {
		if sel.full() {
			break
		}
		p := f.Positions[i]
		if !sel.open(p.Signature) {
			continue
		}
		if err := l.label(ctx, &p); err != nil {
			return out, err
		}
		sel.take(&p)
		out.Positions = append(out.Positions, p)
		if err := l.report(len(out.Positions), sel); err != nil {
			return out, err
		}
	}
	if short := sel.short(); len(short) > 0 {
		return out, fmt.Errorf("%w: %v", ErrShort, short)
	}
	return out, nil
}

func (l *Labeller) label(ctx context.Context, p *Position) error {
	b, err := board.ParseFEN(p.FEN)
	if err != nil {
		return fmt.Errorf("%s: %w", p.FEN, err)
	}
	if p.Category, err = l.Judge(ctx, p.FEN); err != nil {
		return err
	}
	p.Baseline = l.Baseline(&b)
	return nil
}

func (l *Labeller) report(queried int, sel *selection) error {
	if queried%progressEvery != 0 {
		return nil
	}
	line := fmt.Appendf(nil, "queried %d kept", queried)
	for s := range NumSections {
		line = fmt.Appendf(line, " %v %d/%d", s, sel.kept[s], SectionCaps[s])
	}
	_, err := l.Progress.Write(append(line, '\n'))
	return err
}
