package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/labelstats"
)

var errLabelsUsage = errors.New("usage: training labels-summary <games dir>")

func summariseLabels(args []string, stdout, _ io.Writer) error {
	if len(args) != 1 {
		return errLabelsUsage
	}
	header, err := readHeader(args[0])
	if err != nil {
		return err
	}
	s, err := labelstats.NewStats(&header.Recipe)
	if err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	if !chunkExists(args[0], 0) {
		return errNoGames
	}
	for chunk := uint64(0); chunkExists(args[0], chunk); chunk++ {
		games, err := readChunk(args[0], &header.Recipe, chunk)
		if err != nil {
			return err
		}
		for i := range games {
			s.Add(&games[i])
		}
	}
	if _, err := io.WriteString(stdout, header.Format()+s.Text()); err != nil {
		return fmt.Errorf("write the summary: %w", err)
	}
	return nil
}
