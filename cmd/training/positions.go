package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positions"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	positionsSummaryName = "summary.txt"
	positionsSuffix      = ".txt"
)

var (
	errPositionsUsage = errors.New("usage: training positions -out <new dir> <games dir> [<games dir>]")
	errNoGames        = errors.New("no chunk of games to read")
)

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
	o, err := createSetFiles(*out, positionsFileNames())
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

func sampleRuns(dirs []string, headers []selfplay.Header, o *setFiles) (string, error) {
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

func positionsFileNames() []string {
	names := make([]string, positions.NumSets)
	for set := range positions.NumSets {
		names[set] = set.String() + positionsSuffix
	}
	return names
}

func sampleChunks(dir string, r *selfplay.Recipe, sampler *positions.Sampler, o *setFiles) error {
	if !chunkExists(dir, 0) {
		return errNoGames
	}
	for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
		games, err := readChunk(dir, r, chunk)
		if err != nil {
			return err
		}
		for i := range games {
			if err := writePositions(o.writers[positions.SetOf(&games[i])], sampler.Sample(&games[i])); err != nil {
				return err
			}
		}
	}
	return nil
}

func writePositions(w *bufio.Writer, kept []positions.Labelled) error {
	for i := range kept {
		if _, err := w.WriteString(kept[i].Line()); err != nil {
			return fmt.Errorf("write the positions: %w", err)
		}
	}
	return nil
}
