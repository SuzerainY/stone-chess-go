package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const defaultPGNGames = 20

var (
	errSummaryUsage = errors.New("usage: training games-summary <dir>")
	errPGNUsage     = errors.New("usage: training games-pgn [-first n] [-count n] <dir>")
	errPGNRange     = errors.New("want -count of at least 1 and games that have been played")
	errNoGames      = errors.New("no chunk of games to read")
)

func summariseGames(args []string, stdout, _ io.Writer) error {
	if len(args) != 1 {
		return errSummaryUsage
	}
	header, err := readHeader(args[0])
	if err != nil {
		return err
	}
	s := selfplay.NewSummary(&header.Recipe)
	for chunk := uint64(0); chunkExists(args[0], chunk); chunk++ {
		games, err := readChunk(args[0], &header.Recipe, chunk)
		if err != nil {
			return err
		}
		s.Add(games)
	}
	if _, err := io.WriteString(stdout, header.Format()+s.Text()); err != nil {
		return fmt.Errorf("write the summary: %w", err)
	}
	return nil
}

func writeGamesPGN(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("training games-pgn", flag.ContinueOnError)
	flags.SetOutput(stderr)
	first := flags.Uint64("first", 0, "number of the first game")
	count := flags.Uint64("count", defaultPGNGames, "number of games")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() != 1 {
		return errPGNUsage
	}
	header, err := readHeader(flags.Arg(0))
	if err != nil {
		return err
	}
	games, err := gamesFrom(flags.Arg(0), &header.Recipe, *first, *count)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(stdout, selfplay.PGN(games)); err != nil {
		return fmt.Errorf("write the games: %w", err)
	}
	return nil
}

func gamesFrom(dir string, r *selfplay.Recipe, first, count uint64) ([]selfplay.Game, error) {
	last := first + count
	if count < 1 || last < first {
		return nil, errPGNRange
	}
	var games []selfplay.Game
	for chunk := first / selfplay.GamesPerChunk; chunk*selfplay.GamesPerChunk < last; chunk++ {
		if !chunkExists(dir, chunk) {
			return nil, fmt.Errorf("chunk %d: %w", chunk, errPGNRange)
		}
		chunkGames, err := readChunk(dir, r, chunk)
		if err != nil {
			return nil, err
		}
		games = append(games, chunkGames...)
	}
	offset := first % selfplay.GamesPerChunk
	return games[offset : offset+count], nil
}

func readHeader(dir string) (selfplay.Header, error) {
	text, err := os.ReadFile(filepath.Join(dir, headerName))
	if err != nil {
		return selfplay.Header{}, fmt.Errorf("read the header: %w", err)
	}
	h, err := selfplay.ParseHeader(string(text))
	if err != nil {
		return selfplay.Header{}, fmt.Errorf("read the header: %w", err)
	}
	return h, nil
}

func chunkExists(dir string, chunk uint64) bool {
	_, err := os.Stat(chunkPath(dir, chunk))
	return err == nil
}

func readChunk(dir string, r *selfplay.Recipe, chunk uint64) ([]selfplay.Game, error) {
	packed, err := os.ReadFile(chunkPath(dir, chunk))
	if err != nil {
		return nil, fmt.Errorf("read chunk %d: %w", chunk, err)
	}
	return unpackChunk(packed, r, chunk)
}

func unpackChunk(packed []byte, r *selfplay.Recipe, chunk uint64) ([]selfplay.Game, error) {
	unpacked, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, fmt.Errorf("unpack chunk %d: %w", chunk, err)
	}
	text, err := io.ReadAll(unpacked)
	if err != nil {
		return nil, fmt.Errorf("unpack chunk %d: %w", chunk, err)
	}
	games, err := selfplay.ParseChunk(string(text), r, chunk)
	if err != nil {
		return nil, fmt.Errorf("read chunk %d: %w", chunk, err)
	}
	return games, nil
}
