package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/bench"
	"github.com/SuzerainY/stone-chess-go/internal/search"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/internal/version"
)

const (
	defaultGames         = 200_000
	maxGames             = 10_000_000
	defaultGameNodes     = 20_000
	defaultPlyCap        = 1_000
	startNodes           = 5_000
	startMaxScore        = 300
	randomPlies          = 8
	gameHashMB           = 16
	headerName           = "header.txt"
	chunkPattern         = "games-%06d.txt.gz"
	partialSuffix        = ".partial"
	millisecondsRounding = time.Millisecond
)

var (
	errGames    = fmt.Errorf("want a multiple of %d games, at most %d", selfplay.GamesPerChunk, maxGames)
	errOtherRun = errors.New(headerName + " belongs to another run: other recipe, engine or evaluation")
)

type gamesRequest struct {
	dir     string
	games   int
	workers int
	recipe  selfplay.Recipe
}

func playGames(args []string, _, stderr io.Writer) error {
	r, err := parseGamesRequest(args, stderr)
	if err != nil {
		return err
	}
	header, err := runHeader(&r.recipe)
	if err != nil {
		return err
	}
	if err := claimDirectory(r.dir, &header); err != nil {
		return err
	}
	chunks := uint64(r.games / selfplay.GamesPerChunk)
	for chunk := range chunks {
		if err := playChunk(&r, chunk, chunks, stderr); err != nil {
			return err
		}
	}
	return writeGameSums(r.dir, chunks)
}

func parseGamesRequest(args []string, stderr io.Writer) (gamesRequest, error) {
	r := gamesRequest{recipe: selfplay.Recipe{
		StartNodes: startNodes, StartMaxScore: startMaxScore, RandomPlies: randomPlies, HashMB: gameHashMB,
	}}
	flags := flag.NewFlagSet("training games", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&r.dir, "out", "", "directory for the games")
	flags.IntVar(&r.games, "games", defaultGames, "number of games")
	flags.Uint64Var(&r.recipe.Seed, "seed", defaultSeed, "seed for the starts")
	flags.Uint64Var(&r.recipe.Nodes, "nodes", defaultGameNodes, "nodes a move")
	flags.IntVar(&r.recipe.PlyCap, "ply-cap", defaultPlyCap, "plies after which a game ends with no result")
	flags.IntVar(&r.workers, "workers", runtime.NumCPU(), "games at a time")
	if err := flags.Parse(args); err != nil {
		return gamesRequest{}, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() > 0 {
		return gamesRequest{}, fmt.Errorf("%q: %w", flags.Args(), errArguments)
	}
	if err := r.validate(); err != nil {
		return gamesRequest{}, err
	}
	return r, nil
}

func (r *gamesRequest) validate() error {
	switch {
	case r.dir == "":
		return errNoDirectory
	case r.games < selfplay.GamesPerChunk || r.games > maxGames || r.games%selfplay.GamesPerChunk != 0:
		return fmt.Errorf("%d: %w", r.games, errGames)
	}
	if err := r.recipe.Validate(); err != nil {
		return err
	}
	return validateWorkers(r.workers)
}

func runHeader(r *selfplay.Recipe) (selfplay.Header, error) {
	result, err := bench.Run(search.DefaultHashMB)
	if err != nil {
		return selfplay.Header{}, fmt.Errorf("run the bench: %w", err)
	}
	return selfplay.Header{
		Recipe: *r, Engine: version.String(), Bench: result.Nodes, Evaluation: selfplay.EvaluationFingerprint(),
	}, nil
}

func claimDirectory(dir string, h *selfplay.Header) error {
	if err := os.MkdirAll(dir, directoryMode); err != nil {
		return fmt.Errorf("make the directory: %w", err)
	}
	path := filepath.Join(dir, headerName)
	existing, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return writeFile(path, []byte(h.Format()))
	case err != nil:
		return fmt.Errorf("read the header: %w", err)
	case string(existing) != h.Format():
		return errOtherRun
	}
	return nil
}

func chunkPath(dir string, chunk uint64) string {
	return filepath.Join(dir, fmt.Sprintf(chunkPattern, chunk))
}

func playChunk(r *gamesRequest, chunk, chunks uint64, stderr io.Writer) error {
	path := chunkPath(r.dir, chunk)
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	start := time.Now()
	text := selfplay.FormatChunk(selfplay.PlayChunk(&r.recipe, chunk, r.workers), &r.recipe)
	packed, err := gzipped(text)
	if err != nil {
		return err
	}
	if err := writeFile(path+partialSuffix, packed); err != nil {
		return err
	}
	if err := os.Rename(path+partialSuffix, path); err != nil {
		return fmt.Errorf("finish chunk %d: %w", chunk, err)
	}
	elapsed := time.Since(start).Round(millisecondsRounding)
	_, err = fmt.Fprintf(stderr, "chunk %d of %d in %v\n", chunk+1, chunks, elapsed)
	return err
}

func gzipped(text string) ([]byte, error) {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := io.WriteString(w, text); err != nil {
		return nil, fmt.Errorf("compress: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("compress: %w", err)
	}
	return b.Bytes(), nil
}

func writeFile(path string, content []byte) error {
	if err := os.WriteFile(path, content, fileMode); err != nil {
		return fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	return nil
}

func writeGameSums(dir string, chunks uint64) error {
	names := []string{headerName}
	for chunk := range chunks {
		names = append(names, filepath.Base(chunkPath(dir, chunk)))
	}
	var sums bytes.Buffer
	for _, name := range names {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(content), name)
	}
	return writeFile(filepath.Join(dir, sumsName), sums.Bytes())
}
