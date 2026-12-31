package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/typecounts"
	"github.com/SuzerainY/stone-chess-go/v2/internal/version"
)

const (
	countsRunFileName    = "run.txt"
	typesFileName        = "types.tsv"
	pairsFileName        = "pairs.tsv"
	printedPairsFileName = "printed-pairs.tsv"
	stepsFileName        = "steps.tsv"
	typeCountsSelection  = "every record netdata's train selector takes, none sampled"
)

var errTypeCountsUsage = errors.New("usage: training type-counts -out <new dir> -commit <commit> <games dir>")

type typeCountsOptions struct {
	dir, out, commit string
}

func countTypes(args []string, stdout, stderr io.Writer) error {
	o, err := parseTypeCountsOptions(args, stderr)
	if err != nil {
		return err
	}
	list, err := positiontypes.ThisList()
	if err != nil {
		return err
	}
	text, err := os.ReadFile(filepath.Join(o.dir, headerName))
	if err != nil {
		return err
	}
	header, err := readHeader(o.dir)
	if err != nil {
		return err
	}
	var c typecounts.Counts
	if err := countTrain(o.dir, &header.Recipe, &c); err != nil {
		return err
	}
	r := typecounts.Run{
		List: list.Version, Fingerprint: list.Fingerprint, GamesSHA256: sha256Text(text),
		Selection: typeCountsSelection, Commit: o.commit, Program: version.String(), Positions: c.Positions,
	}
	pairs := c.PairTable()
	printed := typecounts.Printed(pairs)
	if err := o.write(&r, &c, pairs, printed); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "positions %d, printed pairs %d\n", c.Positions, len(printed))
	return err
}

func parseTypeCountsOptions(args []string, stderr io.Writer) (*typeCountsOptions, error) {
	flags := flag.NewFlagSet("training type-counts", flag.ContinueOnError)
	flags.SetOutput(stderr)
	o := &typeCountsOptions{}
	flags.StringVar(&o.out, "out", "", "new directory for the count files")
	flags.StringVar(&o.commit, "commit", "", "the commit of the code that counts")
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("parse flags: %w", err)
	}
	if o.out == "" || o.commit == "" || flags.NArg() != 1 {
		return nil, errTypeCountsUsage
	}
	o.dir = flags.Arg(0)
	return o, refuseExisting(o.out)
}

func countTrain(dir string, r *selfplay.Recipe, c *typecounts.Counts) error {
	selector, err := selectorFor(dir, r, netdata.Train)
	if err != nil {
		return err
	}
	var tagger positiontypes.Tagger
	var held [positiontypes.NumSteps]bool
	return eachChunk(dir, r, func(games []selfplay.Game) error {
		for i := range games {
			selector.Select(&games[i], func(rec *netdata.Record) {
				c.Add(tagger.Stepped(rec.Position, &held), &held)
			})
		}
		return nil
	})
}

func (o *typeCountsOptions) write(r *typecounts.Run, c *typecounts.Counts, pairs, printed []typecounts.Pair) error {
	var run, types, all, chosen, steps bytes.Buffer
	if err := errors.Join(
		typecounts.WriteRun(&run, r),
		typecounts.WriteTypes(&types, c),
		typecounts.WritePairs(&all, pairs, c.Positions),
		typecounts.WritePairs(&chosen, printed, c.Positions),
		typecounts.WriteSteps(&steps, c),
	); err != nil {
		return err
	}
	if err := os.Mkdir(o.out, directoryMode); err != nil {
		return err
	}
	return errors.Join(
		writeFile(filepath.Join(o.out, countsRunFileName), run.Bytes()),
		writeFile(filepath.Join(o.out, typesFileName), types.Bytes()),
		writeFile(filepath.Join(o.out, pairsFileName), all.Bytes()),
		writeFile(filepath.Join(o.out, printedPairsFileName), chosen.Bytes()),
		writeFile(filepath.Join(o.out, stepsFileName), steps.Bytes()),
	)
}
