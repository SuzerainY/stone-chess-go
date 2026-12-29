package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/relabel"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const relabelledSuffix = "-relabelled"

var errRelabelUsage = errors.New(
	"usage: training relabel -nodes <n> -soft-nodes <n> -out <new dir> [-workers n] <games dir>")

type relabelOptions struct {
	nodes, softNodes uint64
	workers          int
	out, dir         string
}

type relabelWriters struct {
	original, relabelled *bufio.Writer
}

func (nodes benchNodes) relabelNetData(args []string, _, stderr io.Writer) error {
	o, err := parseRelabelOptions(args, stderr)
	if err != nil {
		return err
	}
	header, err := readHeader(o.dir)
	if err != nil {
		return err
	}
	train, err := netdata.NewSelector(&header.Recipe)
	if err != nil {
		return fmt.Errorf("%s: %w", o.dir, err)
	}
	if err := nodes.checkEngine(&header); err != nil {
		return err
	}
	if !chunkExists(o.dir, 0) {
		return errNoGames
	}
	files, err := createSetFiles(o.out, relabelFileNames())
	if err != nil {
		return err
	}
	summary, err := relabelSets(&o, &header.Recipe, train, files)
	if err != nil {
		return errors.Join(err, files.close())
	}
	if err := files.finish(); err != nil {
		return err
	}
	limits := fmt.Sprintf("relabelled at nodes %d, soft-nodes %d\n", o.nodes, o.softNodes)
	return writeFile(filepath.Join(o.out, netDataSummaryName), []byte(header.Format()+limits+summary))
}

func parseRelabelOptions(args []string, stderr io.Writer) (relabelOptions, error) {
	flags := flag.NewFlagSet("training relabel", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var o relabelOptions
	flags.Uint64Var(&o.nodes, "nodes", 0, "hard node limit of the new labels")
	flags.Uint64Var(&o.softNodes, "soft-nodes", 0, "soft node limit of the new labels")
	flags.StringVar(&o.out, "out", "", "new directory for the positions")
	flags.IntVar(&o.workers, "workers", runtime.NumCPU(), "searches at a time")
	if err := flags.Parse(args); err != nil {
		return relabelOptions{}, fmt.Errorf("parse flags: %w", err)
	}
	if o.out == "" || flags.NArg() != 1 || o.workers < 1 {
		return relabelOptions{}, errRelabelUsage
	}
	o.dir = flags.Arg(0)
	return o, nil
}

func relabelFileNames() []string {
	names := make([]string, 0, 2*netdata.NumSets)
	for set := range netdata.NumSets {
		names = append(names, set.String()+netDataSuffix, set.String()+relabelledSuffix+netDataSuffix)
	}
	return names
}

func relabelSets(o *relabelOptions, r *selfplay.Recipe, train *netdata.Selector, files *setFiles) (string, error) {
	selectors := [netdata.NumSets]*netdata.Selector{netdata.Train: train}
	var summary strings.Builder
	for set := range netdata.NumSets {
		if set == netdata.Validation {
			selectors[set] = train.Validation()
		}
		rl, err := relabel.New(r, o.nodes, o.softNodes, o.workers)
		if err != nil {
			return "", err
		}
		w := relabelWriters{original: files.writers[2*set], relabelled: files.writers[2*set+1]}
		if err := relabelChunks(o.dir, r, selectors[set], rl, w); err != nil {
			return "", err
		}
		fmt.Fprintf(&summary, "set %v\n%s%s", set, selectors[set].Counts.Text(), rl.Counts.Text())
	}
	return summary.String(), nil
}

func relabelChunks(dir string, r *selfplay.Recipe, s *netdata.Selector, rl *relabel.Relabeller,
	w relabelWriters,
) error {
	var items []relabel.Item
	var record []byte
	var written error
	write := func(to *bufio.Writer, b *netdata.BulletBoard) {
		record = b.Append(record[:0])
		if written == nil {
			_, written = to.Write(record)
		}
	}
	keep := func(original, relabelled *netdata.BulletBoard) {
		write(w.original, original)
		write(w.relabelled, relabelled)
	}
	for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
		games, err := readChunk(dir, r, chunk)
		if err != nil {
			return err
		}
		items = items[:0]
		for i := range games {
			s.Select(&games[i], func(rec *netdata.Record) { items = append(items, relabel.ItemOf(rec)) })
		}
		rl.Relabel(items, keep)
		if written != nil {
			return fmt.Errorf("write the positions: %w", written)
		}
	}
	return nil
}
