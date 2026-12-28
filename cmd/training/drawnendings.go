package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval/nnue"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/drawnendings"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/version"
)

var (
	errDrawnPositionsUsage = errors.New("usage: training drawn-positions -out <new file> <games dir>")
	errDrawnLabelUsage     = errors.New("usage: training drawn-label -out <new file> <positions file>")
	errDrawnProbeUsage     = errors.New("usage: training drawn-probe -net <file> -scale <s> <labelled file>")
)

func parseOutAndFile(name string, args []string, stderr io.Writer, usage error) (string, string, error) {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "", "new file to write")
	if err := flags.Parse(args); err != nil {
		return "", "", fmt.Errorf("parse flags: %w", err)
	}
	if *out == "" || flags.NArg() != 1 {
		return "", "", usage
	}
	return *out, flags.Arg(0), nil
}

func collectDrawnEndings(args []string, stdout, stderr io.Writer) error {
	out, dir, err := parseOutAndFile("training drawn-positions", args, stderr, errDrawnPositionsUsage)
	if err != nil {
		return err
	}
	c := drawnendings.NewCollector()
	if err := eachRunGame(dir, c.AddSelfPlay); err != nil {
		return err
	}
	file := c.File()
	if err := writeNewFile(out, file.Format()); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "candidates %d\n", len(file.Positions))
	return err
}

func labelDrawnEndings(args []string, _, stderr io.Writer) error {
	out, in, err := parseOutAndFile("training drawn-label", args, stderr, errDrawnLabelUsage)
	if err != nil {
		return err
	}
	f, err := readDrawnEndings(in)
	if err != nil {
		return err
	}
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s: %w", out, os.ErrExist)
	}
	l := drawnendings.Labeller{
		Judge: drawnendings.NewTablebase().Category, Baseline: eval.Evaluate, Progress: stderr,
	}
	labelled, err := l.Label(context.Background(), &f, selfplay.EvaluationFingerprint())
	if err != nil && !errors.Is(err, drawnendings.ErrShort) {
		return fmt.Errorf("label: %w", err)
	}
	return errors.Join(writeNewFile(out, labelled.Format()), err)
}

func readDrawnEndings(path string) (drawnendings.File, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return drawnendings.File{}, fmt.Errorf("read the positions: %w", err)
	}
	f, err := drawnendings.Parse(string(text))
	if err != nil {
		return drawnendings.File{}, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return f, nil
}

func probeDrawnEndings(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("training drawn-probe", flag.ContinueOnError)
	flags.SetOutput(stderr)
	netPath := flags.String("net", "", "the net file")
	scale := flags.Int("scale", 0, "the scale that maps the net's output to the baseline's centipawns")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *netPath == "" || *scale < 1 || *scale > maxNetScale || flags.NArg() != 1 {
		return errDrawnProbeUsage
	}
	f, err := readDrawnEndings(flags.Arg(0))
	if err != nil {
		return err
	}
	data, err := os.ReadFile(*netPath)
	if err != nil {
		return fmt.Errorf("read the net: %w", err)
	}
	net, err := nnue.Parse(data, int32(*scale))
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(*netPath), err)
	}
	report, err := drawnendings.Score(&f, netJudge(net))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "engine %s\nnet %x\nscale %d\n%s", version.Full(), sha256.Sum256(data), *scale,
		report.Text())
	return err
}
