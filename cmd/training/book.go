package main

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/training/openings"
)

const (
	defaultLines          = 500_000
	maxLines              = 1_000_000
	defaultSeed           = 1
	defaultMargin         = 50
	maxMargin             = 100
	defaultFirstPlyNodes  = 200_000
	maxNodes              = 10_000_000
	defaultFinalNodes     = 5_000
	defaultFirstPlyWindow = 30
	maxWorkers            = 1024
	uciName               = "stone-openings.uci"
	pgnName               = "stone-openings.pgn"
	epdName               = "stone-openings.epd"
	sumsName              = "SHA256SUMS"
	directoryMode         = 0o755
	fileMode              = 0o644
)

var (
	errNoDirectory    = errors.New("want -out <dir>")
	errArguments      = errors.New("unexpected arguments")
	errLines          = fmt.Errorf("want 1 to %d lines", maxLines)
	errMargin         = fmt.Errorf("want a margin of 0 to %d centipawns", maxMargin)
	errFirstPlyNodes  = fmt.Errorf("want 1 to %d nodes for the first plies", maxNodes)
	errCandidateNodes = fmt.Errorf("want 0 to %d nodes for each candidate after the first plies", maxNodes)
	errFinalNodes     = fmt.Errorf("want 1 to %d nodes for the final position", maxNodes)
	errFirstPlyWindow = fmt.Errorf("want a window of 1 to %d centipawns for the first plies", maxMargin)
	errWorkers        = fmt.Errorf("want 1 to %d workers", maxWorkers)
	errCheckUsage     = errors.New("usage: training book-check [-final-nodes 5000] [-workers n] <dir>")
	errSums           = errors.New(sumsName + " does not match the files")
)

type bookRequest struct {
	dir     string
	recipe  openings.Recipe
	lines   int
	workers int
}

type checkRequest struct {
	dir        string
	finalNodes uint64
	workers    int
}

type namedText struct {
	name, text string
}

func makeBook(args []string, _, stderr io.Writer) error {
	r, err := parseBookRequest(args, stderr)
	if err != nil {
		return err
	}
	lines, err := openings.Make(r.recipe, r.lines, r.workers, func(t openings.Tally) error {
		_, err := fmt.Fprintln(stderr, progressText(t, r.lines))
		return err
	})
	if err != nil {
		return fmt.Errorf("make the book: %w", err)
	}
	return writeBook(r.dir, openings.Format(lines))
}

func progressText(t openings.Tally, lines int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d of %d lines", t[openings.Accepted], lines)
	for v, drafts := range t {
		if verdict := openings.Verdict(v); verdict != openings.Accepted {
			fmt.Fprintf(&b, ", %d %v", drafts, verdict)
		}
	}
	return b.String()
}

func parseBookRequest(args []string, stderr io.Writer) (bookRequest, error) {
	var r bookRequest
	flags := flag.NewFlagSet("training book", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&r.dir, "out", "", "directory for the book")
	flags.IntVar(&r.lines, "lines", defaultLines, "number of lines")
	flags.Uint64Var(&r.recipe.Seed, "seed", defaultSeed, "seed for the drafts")
	flags.IntVar(&r.recipe.Margin, "margin", defaultMargin, "centipawns a move may be below the best")
	flags.Uint64Var(&r.recipe.FirstPlyNodes, "first-ply-nodes", defaultFirstPlyNodes,
		"nodes that score each move of the first two plies")
	flags.IntVar(&r.recipe.FirstPlyWindow, "first-ply-window", defaultFirstPlyWindow,
		"centipawns below the best at which a move of the first two plies is never drawn")
	flags.Uint64Var(&r.recipe.CandidateNodes, "candidate-nodes", 0,
		"nodes that score each drawn candidate after the first two plies; 0 searches every move instead")
	flags.Uint64Var(&r.recipe.FinalNodes, "final-nodes", defaultFinalNodes, "nodes that judge the final position")
	flags.IntVar(&r.workers, "workers", runtime.NumCPU(), "searches at a time")
	if err := flags.Parse(args); err != nil {
		return bookRequest{}, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() > 0 {
		return bookRequest{}, fmt.Errorf("%q: %w", flags.Args(), errArguments)
	}
	if err := r.validate(); err != nil {
		return bookRequest{}, err
	}
	return r, nil
}

func (r *bookRequest) validate() error {
	if r.dir == "" {
		return errNoDirectory
	}
	return cmp.Or(
		within(r.lines, 1, maxLines, errLines),
		within(r.recipe.Margin, 0, maxMargin, errMargin),
		within(r.recipe.FirstPlyNodes, 1, maxNodes, errFirstPlyNodes),
		within(r.recipe.FirstPlyWindow, 1, maxMargin, errFirstPlyWindow),
		within(r.recipe.CandidateNodes, 0, maxNodes, errCandidateNodes),
		validateFinalNodes(r.recipe.FinalNodes),
		validateWorkers(r.workers),
	)
}

func within[T cmp.Ordered](value, low, high T, outside error) error {
	if value < low || value > high {
		return fmt.Errorf("%v: %w", value, outside)
	}
	return nil
}

func validateFinalNodes(nodes uint64) error {
	return within(nodes, 1, maxNodes, errFinalNodes)
}

func validateWorkers(workers int) error {
	return within(workers, 1, maxWorkers, errWorkers)
}

func checkBook(args []string, stdout, stderr io.Writer) error {
	r, err := parseCheckRequest(args, stderr)
	if err != nil {
		return err
	}
	files, err := readBook(r.dir)
	if err != nil {
		return err
	}
	statistics, faults := openings.Check(files, r.finalNodes, r.workers)
	if _, err := io.WriteString(stdout, statistics); err != nil {
		return fmt.Errorf("write the statistics: %w", err)
	}
	return faults
}

func parseCheckRequest(args []string, stderr io.Writer) (checkRequest, error) {
	flags := flag.NewFlagSet("training book-check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	finalNodes := flags.Uint64("final-nodes", defaultFinalNodes, "nodes that judge each final position")
	workers := flags.Int("workers", runtime.NumCPU(), "searches at a time")
	if err := flags.Parse(args); err != nil {
		return checkRequest{}, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() != 1 {
		return checkRequest{}, errCheckUsage
	}
	if err := validateWorkers(*workers); err != nil {
		return checkRequest{}, err
	}
	if err := validateFinalNodes(*finalNodes); err != nil {
		return checkRequest{}, err
	}
	return checkRequest{dir: flags.Arg(0), finalNodes: *finalNodes, workers: *workers}, nil
}

func bookTexts(f openings.Files) []namedText {
	return []namedText{{uciName, f.UCI}, {pgnName, f.PGN}, {epdName, f.EPD}}
}

func sums(f openings.Files) string {
	var b strings.Builder
	for _, file := range bookTexts(f) {
		fmt.Fprintf(&b, "%x  %s\n", sha256.Sum256([]byte(file.text)), file.name)
	}
	return b.String()
}

func writeBook(dir string, f openings.Files) error {
	if err := os.MkdirAll(dir, directoryMode); err != nil {
		return fmt.Errorf("make the directory: %w", err)
	}
	for _, file := range append(bookTexts(f), namedText{sumsName, sums(f)}) {
		if err := os.WriteFile(filepath.Join(dir, file.name), []byte(file.text), fileMode); err != nil {
			return fmt.Errorf("write the book: %w", err)
		}
	}
	return nil
}

func readBook(dir string) (openings.Files, error) {
	names := []string{uciName, pgnName, epdName, sumsName}
	texts := make([]string, len(names))
	for i, name := range names {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return openings.Files{}, fmt.Errorf("read the book: %w", err)
		}
		texts[i] = string(content)
	}
	f := openings.Files{UCI: texts[0], PGN: texts[1], EPD: texts[2]}
	if sums(f) != texts[3] {
		return openings.Files{}, errSums
	}
	return f, nil
}
