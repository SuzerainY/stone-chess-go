package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positions"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/texel"
)

const (
	defaultEpochs = 1000
	defaultRate   = 1.0
)

var (
	errTexelKUsage   = errors.New("usage: training texel-k <positions dir>")
	errTexelFitUsage = errors.New(
		"usage: training texel-fit -k <k> -out <file> [-new term] [-epochs n] [-rate r] [-workers n] <positions dir>")
	errFitSettings  = errors.New("want a positive k, epochs and rate")
	errNoPullPasses = errors.New("no pull's weights pass the checks")
)

type fitRequest struct {
	dir  string
	out  string
	term texel.Term
	fit  texel.Fit
}

type fitSets struct {
	train, heldOut *texel.Set
}

func fitK(args []string, stdout, _ io.Writer) error {
	if len(args) != 1 {
		return errTexelKUsage
	}
	train, err := readPositions(args[0], positions.Train)
	if err != nil {
		return err
	}
	start := eval.CurrentWeights()
	p := texel.ParamsOf(&start)
	k := texel.FitK(train, &p)
	_, err = fmt.Fprintf(stdout, "k %.6g\nloss %.6f\n", k, train.Loss(k, &p, runtime.NumCPU()))
	return err
}

func fitWeights(args []string, stdout, stderr io.Writer) error {
	r, err := parseFitRequest(args, stderr)
	if err != nil {
		return err
	}
	sets, err := readSets(r.dir)
	if err != nil {
		return err
	}
	current := eval.CurrentWeights()
	start := texel.ParamsOf(&current)
	var report strings.Builder
	fmt.Fprintf(&report, "start train %.6f held-out %.6f\n",
		sets.train.Loss(r.fit.K, &start, r.fit.Workers), sets.heldOut.Loss(r.fit.K, &start, r.fit.Workers))
	seen := sets.train.Occupancy()
	report.WriteString(texel.DescribeMobility(seen) + texel.DescribeDanger(seen) + texel.DescribePawnDefects(seen))
	best, err := r.choose(sets, &current, &report)
	if err == nil {
		err = writeWeights(r.out, &best.Weights)
	}
	_, werr := io.WriteString(stdout, report.String())
	return errors.Join(err, werr)
}

func readSets(dir string) (*fitSets, error) {
	train, err := readPositions(dir, positions.Train)
	if err != nil {
		return nil, err
	}
	heldOut, err := readPositions(dir, positions.HeldOut)
	return &fitSets{train: train, heldOut: heldOut}, err
}

func (r *fitRequest) choose(sets *fitSets, current *eval.Weights, report *strings.Builder) (texel.Result, error) {
	if r.term == texel.NoTerm {
		return r.stage(sets, texel.Whole(), current, report)
	}
	without := texel.WithTerm(current, &eval.Weights{}, r.term)
	base, err := r.stage(sets, texel.WithoutTerm(r.term), &without, report)
	if err != nil {
		return texel.Result{}, err
	}
	added := texel.WithTerm(&base.Weights, current, r.term)
	best, err := r.stage(sets, texel.TermAlone(r.term), &added, report)
	if err == nil {
		fmt.Fprintf(report, "gain %.6f\n", base.Exact-best.Exact)
	}
	return best, err
}

func (r *fitRequest) stage(
	sets *fitSets, s texel.Scope, start *eval.Weights, report *strings.Builder,
) (texel.Result, error) {
	fmt.Fprintf(report, "fit %v\n", s)
	p := texel.ParamsOf(start)
	results := r.fit.Results(sets.train, sets.heldOut, &p, s)
	for i := range results {
		if err := r.judge(&results[i], start, sets.train.Occupancy(), s); err != nil {
			return texel.Result{}, err
		}
		if err := reportResult(report, &results[i], start); err != nil {
			return texel.Result{}, err
		}
		report.WriteString(s.TermWeights(&results[i].Weights))
	}
	best, found := texel.Best(results)
	if !found {
		return texel.Result{}, errNoPullPasses
	}
	fmt.Fprintf(report, "chose pull %g\nheld-out exact %.6f\n", best.Pull, best.Exact)
	return best, nil
}

func (r *fitRequest) judge(fitted *texel.Result, start *eval.Weights, seen *texel.Occupancy, s texel.Scope) error {
	exact, err := exactHeldOutLoss(r.dir, &fitted.Weights, r.fit.K)
	if err != nil {
		return err
	}
	fitted.Exact = exact
	fitted.Failures, err = texel.Failures(&fitted.Weights, start, seen, s)
	return err
}

func reportResult(report *strings.Builder, fitted *texel.Result, start *eval.Weights) error {
	verdict := "pass"
	if len(fitted.Failures) > 0 {
		verdict = "fail " + strings.Join(fitted.Failures, ", ")
	}
	fmt.Fprintf(report, "pull %g train %.6f held-out %.6f exact %.6f checks %s\n",
		fitted.Pull, fitted.Train, fitted.HeldOut, fitted.Exact, verdict)
	margins, err := texel.InformationMargins(&fitted.Weights)
	report.WriteString(texel.DangerReviews(&fitted.Weights, start) + margins)
	return err
}

func parseFitRequest(args []string, stderr io.Writer) (fitRequest, error) {
	var r fitRequest
	flags := flag.NewFlagSet("training texel-fit", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Float64Var(&r.fit.K, "k", 0, "the fixed scale from training texel-k")
	flags.StringVar(&r.out, "out", "", "file for the fitted weights, as Go")
	newTerm := flags.String("new", "", "a term to fit in two stages: the base without it, then it alone")
	flags.IntVar(&r.fit.Epochs, "epochs", defaultEpochs, "steps of each fit")
	flags.Float64Var(&r.fit.Rate, "rate", defaultRate, "first step size, in centipawns")
	flags.IntVar(&r.fit.Workers, "workers", runtime.NumCPU(), "positions scored at a time")
	if err := flags.Parse(args); err != nil {
		return fitRequest{}, fmt.Errorf("parse flags: %w", err)
	}
	if r.out == "" || flags.NArg() != 1 {
		return fitRequest{}, errTexelFitUsage
	}
	r.dir = flags.Arg(0)
	if err := r.parseTerm(*newTerm); err != nil {
		return fitRequest{}, err
	}
	if r.fit.K <= 0 || r.fit.Epochs < 1 || r.fit.Rate <= 0 {
		return fitRequest{}, errFitSettings
	}
	return r, validateWorkers(r.fit.Workers)
}

func (r *fitRequest) parseTerm(name string) error {
	if name == "" {
		return nil
	}
	var err error
	r.term, err = texel.ParseTerm(name)
	return err
}

func readPositions(dir string, set positions.Set) (*texel.Set, error) {
	var s *texel.Set
	err := withPositions(dir, set, func(f *os.File) error {
		var err error
		s, err = texel.ReadSet(f)
		return err
	})
	return s, err
}

func exactHeldOutLoss(dir string, w *eval.Weights, k float64) (float64, error) {
	var loss float64
	err := withPositions(dir, positions.HeldOut, func(f *os.File) error {
		var err error
		loss, err = texel.ExactLoss(f, w, k)
		return err
	})
	return loss, err
}

func withPositions(dir string, set positions.Set, read func(f *os.File) error) error {
	f, err := os.Open(filepath.Join(dir, set.String()+positionsSuffix))
	if err != nil {
		return fmt.Errorf("read the %v positions: %w", set, err)
	}
	if err := errors.Join(read(f), f.Close()); err != nil {
		return fmt.Errorf("read the %v positions: %w", set, err)
	}
	return nil
}

func writeWeights(path string, w *eval.Weights) error {
	source, err := texel.GoSource(w)
	if err != nil {
		return err
	}
	return writeFile(path, source)
}
