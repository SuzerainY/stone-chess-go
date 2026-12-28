package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	netDataSummaryName = "summary.txt"
	netDataSuffix      = ".bin"
)

var errNetDataUsage = errors.New("usage: training netdata -out <new dir> <games dir>")

func writeNetData(args []string, _, stderr io.Writer) error {
	flags := flag.NewFlagSet("training netdata", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "", "new directory for the positions")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *out == "" || flags.NArg() != 1 {
		return errNetDataUsage
	}
	dir := flags.Arg(0)
	header, err := readHeader(dir)
	if err != nil {
		return err
	}
	train, err := netdata.NewSelector(&header.Recipe)
	if err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	if !chunkExists(dir, 0) {
		return errNoGames
	}
	o, err := createSetFiles(*out, netDataFileNames())
	if err != nil {
		return err
	}
	summary, err := selectSets(dir, &header.Recipe, train, o)
	if err != nil {
		return errors.Join(err, o.close())
	}
	if err := o.finish(); err != nil {
		return err
	}
	return writeFile(filepath.Join(*out, netDataSummaryName), []byte(header.Format()+summary))
}

func netDataFileNames() []string {
	names := make([]string, netdata.NumSets)
	for set := range netdata.NumSets {
		names[set] = set.String() + netDataSuffix
	}
	return names
}

func selectSets(dir string, r *selfplay.Recipe, train *netdata.Selector, o *setFiles) (string, error) {
	if err := selectChunks(dir, r, train, o.writers[netdata.Train]); err != nil {
		return "", err
	}
	validation := train.Validation()
	if err := selectChunks(dir, r, validation, o.writers[netdata.Validation]); err != nil {
		return "", err
	}
	return fmt.Sprintf("set %v\n%sset %v\n%s", netdata.Train, train.Counts.Text(), netdata.Validation,
		validation.Counts.Text()), nil
}

func selectChunks(dir string, r *selfplay.Recipe, s *netdata.Selector, w *bufio.Writer) error {
	var record []byte
	var written error
	keep := func(rec *netdata.Record) {
		b := netdata.BulletBoardOf(rec)
		record = b.Append(record[:0])
		if written == nil {
			_, written = w.Write(record)
		}
	}
	for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
		games, err := readChunk(dir, r, chunk)
		if err != nil {
			return err
		}
		for i := range games {
			s.Select(&games[i], keep)
		}
		if written != nil {
			return fmt.Errorf("write the positions: %w", written)
		}
	}
	return nil
}
