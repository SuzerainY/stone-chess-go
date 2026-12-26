package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
	"github.com/SuzerainY/stone-chess-go/internal/eval/nnue"
	"github.com/SuzerainY/stone-chess-go/internal/training/imbalance"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/internal/version"
)

const (
	pgnSuffix   = ".pgn"
	probeNodes  = 1_000_000
	defaultJobs = 1
	maxNetScale = math.MaxInt32
)

var (
	errImbalancePositionsUsage = errors.New(
		"usage: training imbalance-positions -out <new file> [-pgn <dir>]... <games dir>")
	errImbalanceLabelUsage = errors.New(
		"usage: training imbalance-label -engine <path> -out <new file> [-nodes 1000000] [-jobs 1] <probe file>")
	errImbalanceProbeUsage = errors.New(
		"usage: training imbalance-probe -k <k> -net <file> -scale <s> <labelled probe file>")
	errImbalanceGate = errors.New("the net fails the imbalance probe")
)

func collectImbalances(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("training imbalance-positions", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "", "new file for the probe's positions")
	var pgnDirs []string
	flags.Func("pgn", "a directory of PGN games that tops up short imbalances, in order", func(dir string) error {
		pgnDirs = append(pgnDirs, dir)
		return nil
	})
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *out == "" || flags.NArg() != 1 {
		return errImbalancePositionsUsage
	}
	c := imbalance.NewCollector()
	if err := collectSelfPlay(flags.Arg(0), c); err != nil {
		return err
	}
	for _, dir := range pgnDirs {
		if err := collectPGN(dir, c); err != nil {
			return err
		}
	}
	if err := writeNewFile(*out, imbalance.Format(c.Positions())); err != nil {
		return err
	}
	counts := c.Counts()
	var summary strings.Builder
	for i := range netdata.NumImbalances {
		fmt.Fprintf(&summary, "%v positions %d minimum %d\n", i, counts[i], imbalance.Minimums[i])
	}
	_, err := io.WriteString(stdout, summary.String())
	return err
}

func collectSelfPlay(dir string, c *imbalance.Collector) error {
	header, err := readHeader(dir)
	if err != nil {
		return err
	}
	s, err := netdata.NewSelector(&header.Recipe)
	if err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	if !chunkExists(dir, 0) {
		return errNoGames
	}
	for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
		games, err := readChunk(dir, &header.Recipe, chunk)
		if err != nil {
			return err
		}
		for i := range games {
			c.AddSelfPlay(s, &games[i])
		}
	}
	return nil
}

func collectPGN(dir string, c *imbalance.Collector) error {
	source := filepath.Base(dir)
	return filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(path, pgnSuffix) {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		if err := c.AddPGN(source, string(text)); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
}

func labelImbalances(args []string, _, stderr io.Writer) error {
	flags := flag.NewFlagSet("training imbalance-label", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var l imbalance.Labeller
	out := flags.String("out", "", "new file for the labelled positions")
	flags.StringVar(&l.Path, "engine", "", "the reference engine, which must offer UCI_ShowWDL")
	flags.Uint64Var(&l.Nodes, "nodes", probeNodes, "the nodes of each position's search")
	flags.IntVar(&l.Jobs, "jobs", defaultJobs, "engines run at once, one thread each")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *out == "" || l.Path == "" || l.Nodes == 0 || l.Jobs < 1 || flags.NArg() != 1 {
		return errImbalanceLabelUsage
	}
	positions, err := readProbe(flags.Arg(0))
	if err != nil {
		return err
	}
	if err := l.Label(context.Background(), positions); err != nil {
		return fmt.Errorf("label: %w", err)
	}
	return writeNewFile(*out, imbalance.Format(positions))
}

func readProbe(path string) ([]imbalance.Position, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the probe: %w", err)
	}
	positions, err := imbalance.Parse(string(text))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return positions, nil
}

type probeRequest struct {
	k     float64
	net   string
	scale int
	probe string
}

func probeImbalances(args []string, stdout, stderr io.Writer) error {
	r, err := parseProbeRequest(args, stderr)
	if err != nil {
		return err
	}
	positions, err := readProbe(r.probe)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(r.net)
	if err != nil {
		return fmt.Errorf("read the net: %w", err)
	}
	net, err := nnue.Parse(data, int32(r.scale))
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(r.net), err)
	}
	judges := [imbalance.NumJudges]imbalance.Evaluator{imbalance.Baseline: eval.Evaluate, imbalance.Net: netJudge(net)}
	report, err := imbalance.Score(positions, r.k, &judges)
	if err != nil {
		return err
	}
	text := fmt.Sprintf("engine %s\nevaluation %s\nnet %x\nscale %d\n%s", version.Full(),
		selfplay.EvaluationFingerprint(), sha256.Sum256(data), r.scale, report.Text())
	if _, err := io.WriteString(stdout, text); err != nil {
		return err
	}
	if !report.Passes() {
		return errImbalanceGate
	}
	return nil
}

func parseProbeRequest(args []string, stderr io.Writer) (probeRequest, error) {
	flags := flag.NewFlagSet("training imbalance-probe", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var r probeRequest
	flags.Float64Var(&r.k, "k", 0, "the baseline's sigmoid scale K, from training texel-k")
	flags.StringVar(&r.net, "net", "", "the net file")
	flags.IntVar(&r.scale, "scale", 0, "the scale that maps the net's output to the baseline's centipawns")
	if err := flags.Parse(args); err != nil {
		return probeRequest{}, fmt.Errorf("parse flags: %w", err)
	}
	if !(r.k > 0) || r.net == "" || r.scale < 1 || r.scale > maxNetScale || flags.NArg() != 1 {
		return probeRequest{}, errImbalanceProbeUsage
	}
	r.probe = flags.Arg(0)
	return r, nil
}

func netJudge(net *nnue.Net) imbalance.Evaluator {
	var a nnue.Accumulator
	return func(p *board.Position) int {
		net.Refresh(&a, p)
		return net.Evaluate(&a, p.Side())
	}
}
