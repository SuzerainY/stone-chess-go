package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/labelreplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	defaultReplayLabels = 20_000
	defaultReplayCut    = 2_000
)

var (
	errReplayUsage = errors.New("usage: training label-replay [-labels n] [-cut n] [-seed n] [-workers n] <games dir>")
	errOtherEngine = errors.New("the run's bench count or evaluation is not this engine's")
)

type replayOptions struct {
	labels, cut, workers int
	seed                 uint64
	dir                  string
}

func (nodes benchNodes) replayLabels(args []string, stdout, stderr io.Writer) error {
	o, err := parseReplayOptions(args, stderr)
	if err != nil {
		return err
	}
	header, err := readHeader(o.dir)
	if err != nil {
		return err
	}
	plan := labelreplay.NewPlan(o.seed, o.labels, o.cut)
	replayer, err := labelreplay.NewReplayer(&header.Recipe, plan, o.workers)
	if err != nil {
		return fmt.Errorf("%s: %w", o.dir, err)
	}
	if err := nodes.checkEngine(&header); err != nil {
		return err
	}
	if err := eachChunk(o.dir, &header.Recipe, func(games []selfplay.Game) error {
		for i := range games {
			plan.Count(&games[i])
		}
		return nil
	}); err != nil {
		return err
	}
	if err := eachChunk(o.dir, &header.Recipe, replayer.Replay); err != nil {
		return err
	}
	text := fmt.Sprintf("%sseed %d, of %d labels %d cut\n%s", header.Format(), o.seed, plan.Labels, plan.Cut,
		replayer.Report.Text())
	if _, err := io.WriteString(stdout, text); err != nil {
		return fmt.Errorf("write the replay: %w", err)
	}
	return nil
}

func parseReplayOptions(args []string, stderr io.Writer) (replayOptions, error) {
	flags := flag.NewFlagSet("training label-replay", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var o replayOptions
	flags.IntVar(&o.labels, "labels", defaultReplayLabels, "labels in the uniform sample")
	flags.IntVar(&o.cut, "cut", defaultReplayCut, "cut labels in their sample")
	flags.Uint64Var(&o.seed, "seed", 1, "seed of the samples")
	flags.IntVar(&o.workers, "workers", runtime.NumCPU(), "searches at a time")
	if err := flags.Parse(args); err != nil {
		return replayOptions{}, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() != 1 || o.labels < 0 || o.cut < 0 || o.workers < 1 {
		return replayOptions{}, errReplayUsage
	}
	o.dir = flags.Arg(0)
	return o, nil
}

func (nodes benchNodes) checkEngine(h *selfplay.Header) error {
	own, err := nodes.runHeader(&h.Recipe)
	if err != nil {
		return err
	}
	if own.Bench != h.Bench || own.Evaluation != h.Evaluation {
		return errOtherEngine
	}
	return nil
}

func eachChunk(dir string, r *selfplay.Recipe, use func([]selfplay.Game) error) error {
	if !chunkExists(dir, 0) {
		return errNoGames
	}
	for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
		games, err := readChunk(dir, r, chunk)
		if err != nil {
			return err
		}
		if err := use(games); err != nil {
			return fmt.Errorf("chunk %d: %w", chunk, err)
		}
	}
	return nil
}
