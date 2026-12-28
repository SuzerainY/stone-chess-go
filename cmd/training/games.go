package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/bench"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/openings"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positions"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
	"github.com/SuzerainY/stone-chess-go/v2/internal/version"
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
	errGames     = fmt.Errorf("want a multiple of %d games, at most %d", selfplay.GamesPerChunk, maxGames)
	errOtherRun  = errors.New(headerName + " belongs to another run: other recipe, engine or evaluation")
	errFewStarts = errors.New("want a start for every attacking game, half the games")
	errLongStart = errors.New("want every start shorter than the ply cap")
	errLongLine  = errors.New("want every book line and its random plies shorter than the ply cap")
)

type gamesRequest struct {
	dir     string
	starts  string
	book    string
	games   int
	workers int
	recipe  selfplay.Recipe
}

func playGames(args []string, _, stderr io.Writer) error {
	r, err := parseGamesRequest(args, stderr)
	if err != nil {
		return err
	}
	starts, err := r.loadStarts()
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
		if err := playChunk(&r, starts, chunk, chunks, stderr); err != nil {
			return err
		}
	}
	return writeGameSums(r.dir, chunks)
}

func parseGamesRequest(args []string, stderr io.Writer) (gamesRequest, error) {
	r := gamesRequest{recipe: selfplay.Recipe{
		StartNodes: startNodes, StartMaxScore: startMaxScore, HashMB: gameHashMB,
		RandomPlies: selfplay.PlyRange{Min: randomPlies, Max: randomPlies},
	}}
	flags := flag.NewFlagSet("training games", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&r.dir, "out", "", "directory for the games")
	flags.StringVar(&r.starts, "starts", "", "file of attacking starts, from training attack-starts")
	flags.StringVar(&r.book, "book", "", "a book's UCI file, from training book")
	flags.IntVar(&r.games, "games", defaultGames, "number of games")
	flags.Uint64Var(&r.recipe.Seed, "seed", defaultSeed, "seed for the starts")
	flags.Uint64Var(&r.recipe.Nodes, "nodes", defaultGameNodes, "nodes a move")
	flags.Uint64Var(&r.recipe.SoftNodes, "soft-nodes", 0, "nodes after which a move starts no new depth; 0 for none")
	flags.IntVar(&r.recipe.BranchRates[startkinds.Attacking], "attacking-rate", 0,
		"branches per 10000 games from the attacking positions games reach at plies 16 to 30")
	flags.IntVar(&r.recipe.BranchRates[startkinds.Locked], "locked-rate", 0,
		"branches per 10000 games from the locked positions games reach at plies 16 to 30")
	flags.Var(&r.recipe.RandomPlies, "random-plies", "random plies of a standard start: a count, or a range like 6-9")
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
	case r.book != "" && r.starts != "":
		return selfplay.ErrBookStarts
	case r.starts != "" && r.recipe.Branching():
		return fmt.Errorf("%v: %w", r.recipe.BranchRates, selfplay.ErrBranchRate)
	}
	if err := r.recipe.Validate(); err != nil {
		return err
	}
	return validateWorkers(r.workers)
}

func (r *gamesRequest) loadStarts() ([]selfplay.Start, error) {
	if r.book != "" {
		return r.loadBook()
	}
	if r.starts == "" {
		return nil, nil
	}
	text, err := os.ReadFile(r.starts)
	if err != nil {
		return nil, fmt.Errorf("read the starts: %w", err)
	}
	_, starts, err := positions.ParseStarts(string(text))
	if err != nil {
		return nil, fmt.Errorf("read the starts: %w", err)
	}
	r.recipe.Starts = selfplay.StartSet{SHA256: sha256Text(text), Count: len(starts)}
	moves := make([]selfplay.Start, len(starts))
	for i := range starts {
		moves[i] = starts[i].Moves
	}
	return moves, r.checkStarts(moves)
}

func (r *gamesRequest) checkStarts(moves []selfplay.Start) error {
	if r.games/2 > len(moves) {
		return fmt.Errorf("%d starts for %d games: %w", len(moves), r.games, errFewStarts)
	}
	for i, m := range moves {
		if len(m) >= r.recipe.PlyCap {
			return fmt.Errorf("start %d: %w", i, errLongStart)
		}
	}
	return r.recipe.Validate()
}

func (r *gamesRequest) loadBook() ([]selfplay.Start, error) {
	text, err := os.ReadFile(r.book)
	if err != nil {
		return nil, fmt.Errorf("read the book: %w", err)
	}
	lines, err := openings.ParseBook(string(text))
	if err != nil {
		return nil, fmt.Errorf("read the book: %w", err)
	}
	r.recipe.Book = selfplay.StartSet{SHA256: sha256Text(text), Count: len(lines)}
	moves := make([]selfplay.Start, len(lines))
	for i, line := range lines {
		if len(line)+selfplay.MaxBookPlies >= r.recipe.PlyCap {
			return nil, fmt.Errorf("line %d: %w", i+1, errLongLine)
		}
		moves[i] = line
	}
	return moves, r.recipe.Validate()
}

func sha256Text(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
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

func playChunk(r *gamesRequest, starts []selfplay.Start, chunk, chunks uint64, stderr io.Writer) error {
	path := chunkPath(r.dir, chunk)
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	start := time.Now()
	text := selfplay.FormatChunk(selfplay.PlayChunk(&r.recipe, starts, chunk, r.workers))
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
