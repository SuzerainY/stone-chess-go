package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/training/positions"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

const (
	positionsSummaryName = "summary.txt"
	positionsSuffix      = ".txt"
)

var (
	errPositionsUsage = errors.New("usage: training positions -out <new dir> <games dir> [<games dir>]")
	errNoGames        = errors.New("no chunk of games to read")
)

type positionsOutput struct {
	dir     string
	files   [positions.NumSets]*os.File
	writers [positions.NumSets]*bufio.Writer
}

func samplePositions(args []string, _, stderr io.Writer) error {
	flags := flag.NewFlagSet("training positions", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "", "new directory for the positions")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *out == "" || flags.NArg() == 0 {
		return errPositionsUsage
	}
	headers, err := readHeaders(flags.Args())
	if err != nil {
		return err
	}
	o, err := createPositionsOutput(*out)
	if err != nil {
		return err
	}
	summary, err := sampleRuns(flags.Args(), headers, o)
	if err != nil {
		return errors.Join(err, o.close())
	}
	if err := o.finish(); err != nil {
		return err
	}
	return writeFile(filepath.Join(*out, positionsSummaryName), []byte(summary))
}

func readHeaders(dirs []string) ([]selfplay.Header, error) {
	headers := make([]selfplay.Header, len(dirs))
	for i, dir := range dirs {
		h, err := readHeader(dir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dir, err)
		}
		headers[i] = h
	}
	return headers, nil
}

func sampleRuns(dirs []string, headers []selfplay.Header, o *positionsOutput) (string, error) {
	var summary strings.Builder
	sampler := positions.NewSampler(&headers[0].Recipe)
	for i, dir := range dirs {
		if i > 0 {
			sampler = sampler.Following(&headers[i].Recipe)
		}
		if err := sampleChunks(dir, &headers[i].Recipe, sampler, o); err != nil {
			return "", fmt.Errorf("%s: %w", dir, err)
		}
		summary.WriteString(headers[i].Format() + sampler.Counts.Text())
	}
	return summary.String(), nil
}

func createPositionsOutput(dir string) (*positionsOutput, error) {
	if err := os.Mkdir(dir, directoryMode); err != nil {
		return nil, fmt.Errorf("make a new directory: %w", err)
	}
	o := &positionsOutput{dir: dir}
	for set := range positions.NumSets {
		f, err := os.Create(o.path(set) + partialSuffix)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("create the %v positions: %w", set, err), o.close())
		}
		o.files[set], o.writers[set] = f, bufio.NewWriter(f)
	}
	return o, nil
}

func (o *positionsOutput) path(set positions.Set) string {
	return filepath.Join(o.dir, set.String()+positionsSuffix)
}

func sampleChunks(dir string, r *selfplay.Recipe, sampler *positions.Sampler, o *positionsOutput) error {
	if !chunkExists(dir, 0) {
		return errNoGames
	}
	for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
		games, err := readChunk(dir, r, chunk)
		if err != nil {
			return err
		}
		for i := range games {
			if err := o.write(positions.SetOf(&games[i]), sampler.Sample(&games[i])); err != nil {
				return err
			}
		}
	}
	return nil
}

func (o *positionsOutput) write(set positions.Set, kept []positions.Labelled) error {
	for i := range kept {
		if _, err := o.writers[set].WriteString(kept[i].Line()); err != nil {
			return fmt.Errorf("write the %v positions: %w", set, err)
		}
	}
	return nil
}

func (o *positionsOutput) finish() error {
	for set := range positions.NumSets {
		if err := o.writers[set].Flush(); err != nil {
			return errors.Join(fmt.Errorf("write the %v positions: %w", set, err), o.close())
		}
	}
	if err := o.close(); err != nil {
		return err
	}
	for set := range positions.NumSets {
		if err := os.Rename(o.path(set)+partialSuffix, o.path(set)); err != nil {
			return fmt.Errorf("finish the %v positions: %w", set, err)
		}
	}
	return nil
}

func (o *positionsOutput) close() error {
	var errs []error
	for _, f := range o.files {
		if f != nil {
			errs = append(errs, f.Close())
		}
	}
	return errors.Join(errs...)
}
