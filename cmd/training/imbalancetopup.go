package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/imbalance"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	pgnSuffix        = ".pgn"
	topUpBatchPerJob = 4
)

type topUpRequest struct {
	labeller imbalance.Labeller
	games    string
	out      string
	pgnDirs  []string
	probe    string
}

func topUpImbalances(args []string, stdout, stderr io.Writer) error {
	r, err := parseTopUpRequest(args, stderr)
	if err != nil {
		return err
	}
	f, err := readProbe(r.probe)
	if err != nil {
		return err
	}
	t, err := imbalance.NewTopUp(&f)
	if err != nil {
		return err
	}
	if t.Short() {
		if err := r.topUp(t); err != nil {
			return err
		}
	}
	topped := t.File()
	if err := writeNewFile(r.out, topped.Format()); err != nil {
		return err
	}
	_, err = io.WriteString(stdout, t.Text())
	return err
}

func parseTopUpRequest(args []string, stderr io.Writer) (topUpRequest, error) {
	flags := flag.NewFlagSet("training imbalance-topup", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var r topUpRequest
	flags.StringVar(&r.labeller.Path, "engine", "", "the reference engine, which must offer UCI_ShowWDL")
	flags.Uint64Var(&r.labeller.Nodes, "nodes", probeNodes, "the nodes of each position's search")
	flags.IntVar(&r.labeller.Jobs, "jobs", defaultJobs, "engines run at once, one thread each")
	flags.StringVar(&r.games, "games", "", "the labelled run whose training set no top-up position may be in")
	flags.StringVar(&r.out, "out", "", "new file for the topped-up probe")
	flags.Func("pgn", "a directory of PGN games that tops up short imbalances, in order", func(dir string) error {
		r.pgnDirs = append(r.pgnDirs, dir)
		return nil
	})
	if err := flags.Parse(args); err != nil {
		return topUpRequest{}, fmt.Errorf("parse flags: %w", err)
	}
	if r.labeller.Path == "" || r.labeller.Nodes == 0 || r.labeller.Jobs < 1 || r.games == "" || r.out == "" ||
		len(r.pgnDirs) == 0 || flags.NArg() != 1 {
		return topUpRequest{}, errImbalanceTopUpUsage
	}
	r.probe = flags.Arg(0)
	return r, nil
}

func (r *topUpRequest) topUp(t *imbalance.TopUp) error {
	trained, err := trainingSet(r.games)
	if err != nil {
		return err
	}
	for _, dir := range r.pgnDirs {
		if err := addPGNDirectory(dir, t, trained.Kept); err != nil {
			return err
		}
	}
	for batch := t.Next(r.batchSize()); len(batch.Positions) > 0; batch = t.Next(r.batchSize()) {
		err := r.labeller.Label(context.Background(), &batch, selfplay.EvaluationFingerprint(), eval.Evaluate)
		if err != nil {
			return fmt.Errorf("label: %w", err)
		}
		t.Take(&batch)
	}
	return nil
}

func (r *topUpRequest) batchSize() int {
	return r.labeller.Jobs * topUpBatchPerJob
}

func trainingSet(dir string) (*netdata.Selector, error) {
	var train *netdata.Selector
	discard := func(*netdata.Record) {}
	err := eachRunGame(dir, func(s *netdata.Selector, g *selfplay.Game) {
		train = s
		s.Select(g, discard)
	})
	return train, err
}

func addPGNDirectory(dir string, t *imbalance.TopUp, trained func(*board.Position) bool) error {
	source := filepath.Base(dir)
	return filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(path, pgnSuffix) {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		if err := t.AddPGN(source, string(text), trained); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
}
