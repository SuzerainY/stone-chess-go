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

	"github.com/SuzerainY/stone-chess-go/internal/eval"
	"github.com/SuzerainY/stone-chess-go/internal/training/positions"
	"github.com/SuzerainY/stone-chess-go/internal/training/texel"
)

const (
	defaultEpochs = 1000
	defaultRate   = 1.0
)

var (
	errTexelKUsage   = errors.New("usage: training texel-k <positions dir>")
	errTexelFitUsage = errors.New(
		"usage: training texel-fit -k <k> -out <file> [-epochs n] [-rate r] [-workers n] <positions dir>")
	errFitSettings  = errors.New("want a positive k, epochs and rate")
	errNoPullPasses = errors.New("no pull's weights pass the checks")
)

type fitRequest struct {
	dir string
	out string
	fit texel.Fit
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
	train, err := readPositions(r.dir, positions.Train)
	if err != nil {
		return err
	}
	heldOut, err := readPositions(r.dir, positions.HeldOut)
	if err != nil {
		return err
	}
	current := eval.CurrentWeights()
	start := texel.ParamsOf(&current)
	var report strings.Builder
	fmt.Fprintf(&report, "start train %.6f held-out %.6f\n",
		train.Loss(r.fit.K, &start, r.fit.Workers), heldOut.Loss(r.fit.K, &start, r.fit.Workers))
	report.WriteString(texel.DescribeMobility(train.Occupancy()) + texel.DescribeDanger(train.Occupancy()))
	results := r.fit.Results(train, heldOut, &start)
	for i := range results {
		if err := judge(&r, &results[i], &current, train.Occupancy()); err != nil {
			return err
		}
		if err := reportResult(&report, &results[i], &current); err != nil {
			return err
		}
	}
	best, found := texel.Best(results)
	if !found {
		_, err := io.WriteString(stdout, report.String())
		return errors.Join(errNoPullPasses, err)
	}
	fmt.Fprintf(&report, "chose pull %g\nheld-out exact %.6f\n", best.Pull, best.Exact)
	if err := writeWeights(r.out, &best.Weights); err != nil {
		return err
	}
	_, err = io.WriteString(stdout, report.String())
	return err
}

func judge(r *fitRequest, fitted *texel.Result, start *eval.Weights, seen *texel.Occupancy) error {
	exact, err := exactHeldOutLoss(r.dir, &fitted.Weights, r.fit.K)
	if err != nil {
		return err
	}
	fitted.Exact = exact
	fitted.Failures, err = texel.Failures(&fitted.Weights, start, seen)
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
	if r.fit.K <= 0 || r.fit.Epochs < 1 || r.fit.Rate <= 0 {
		return fitRequest{}, errFitSettings
	}
	return r, validateWorkers(r.fit.Workers)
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
