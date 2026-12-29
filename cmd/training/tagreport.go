package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
)

const shortFingerprint = 12

var (
	errTagReportUsage = errors.New(
		"usage: training tag-report [-set train|validation] [-one-in 1] [-seed 1] [-values <file>] <games dir>")
	errOneIn = errors.New("-one-in must be 1 or more")
	setNames = map[string]netdata.Set{
		netdata.Train.String(): netdata.Train, netdata.Validation.String(): netdata.Validation,
	}
)

type tagReportOptions struct {
	dir        string
	set        netdata.Set
	sample     tagreport.Sample
	values     *tagreport.Values
	valuesHead string
}

type tagRun struct {
	o        *tagReportOptions
	recipe   *selfplay.Recipe
	selector *netdata.Selector
	tagger   positiontags.Tagger
	tally    tagreport.Tally
	record   uint64
}

func reportTags(args []string, stdout, stderr io.Writer) error {
	o, err := parseTagReportOptions(args, stderr)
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
	selector, err := selectorFor(o.dir, &header.Recipe, o.set)
	if err != nil {
		return err
	}
	report := &tagRun{o: o, recipe: &header.Recipe, selector: selector}
	if err := report.replay(); err != nil {
		return err
	}
	fingerprint, err := positiontags.Fingerprint()
	if err != nil {
		return err
	}
	head := fmt.Sprintf("tags %s %s, source %x, set %v, sample 1-in-%d seed %d\n%s", positiontags.Version,
		fingerprint[:shortFingerprint], sha256.Sum256(text), o.set, o.sample.OneIn, o.sample.Seed, o.valuesHead)
	return report.tally.Write(stdout, head)
}

func parseTagReportOptions(args []string, stderr io.Writer) (*tagReportOptions, error) {
	flags := flag.NewFlagSet("training tag-report", flag.ContinueOnError)
	flags.SetOutput(stderr)
	set := flags.String("set", netdata.Train.String(), "the set to report: train or validation")
	oneIn := flags.Int("one-in", 1, "count one position in this many")
	seed := flags.Uint64("seed", 1, "seed of the sample")
	values := flags.String("values", "", "a value file keyed by record index")
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("parse flags: %w", err)
	}
	chosen, known := setNames[*set]
	if flags.NArg() != 1 || !known {
		return nil, errTagReportUsage
	}
	if *oneIn < 1 {
		return nil, errOneIn
	}
	o := &tagReportOptions{
		dir: flags.Arg(0), set: chosen, sample: tagreport.Sample{OneIn: *oneIn, Seed: *seed},
		values: &tagreport.Values{},
	}
	if *values == "" {
		return o, nil
	}
	if err := o.readValues(*values); err != nil {
		return nil, err
	}
	return o, nil
}

func (o *tagReportOptions) readValues(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	v, err := tagreport.ParseValues(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := v.For(o.set); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	o.values = v
	o.valuesHead = fmt.Sprintf("values %v %x\n", v.Kind, sha256.Sum256(data))
	return nil
}

func selectorFor(dir string, r *selfplay.Recipe, set netdata.Set) (*netdata.Selector, error) {
	train, err := netdata.NewSelector(r)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	if set == netdata.Train {
		return train, nil
	}
	err = eachChunk(dir, r, func(games []selfplay.Game) error {
		for i := range games {
			train.Select(&games[i], func(*netdata.Record) {})
		}
		return nil
	})
	return train.Validation(), err
}

func (r *tagRun) replay() error {
	err := eachChunk(r.o.dir, r.recipe, func(games []selfplay.Game) error {
		for i := range games {
			bucket := tagreport.BucketOf(games[i].Number)
			r.selector.Select(&games[i], func(rec *netdata.Record) { r.add(bucket, rec) })
		}
		return nil
	})
	if err != nil {
		return err
	}
	return r.o.values.Joined()
}

func (r *tagRun) add(bucket int, rec *netdata.Record) {
	taken := r.o.sample.Takes(r.record)
	value, valued := r.o.values.At(r.record)
	r.record++
	if !taken && !valued {
		return
	}
	s := r.tagger.Of(rec.Position)
	if taken {
		r.tally.Add(bucket, s)
	}
	if valued {
		r.tally.AddValue(bucket, s, value)
	}
}
