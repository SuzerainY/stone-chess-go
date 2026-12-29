package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/gamereview"
)

const (
	defaultNodes        = 1_000_000
	defaultRecheckNodes = 10_000_000
	defaultHash         = 256
	defaultJobs         = 1
)

var (
	errCommand  = errors.New("want a command: scan, batch or match")
	errOut      = errors.New("-out is required")
	errInputs   = errors.New("want at least one PGN file or directory")
	errOracle   = errors.New("-oracle is required")
	errPositive = errors.New("-nodes, -recheck-nodes, -hash and -jobs must be at least 1")
	errOption   = errors.New("-option wants Name=Value")
	errOwned    = errors.New("-option cannot set an option batch owns")
)

var ownedOptions = map[string]string{
	"threads": "batch runs each oracle on one thread; use -jobs for more oracles",
	"hash":    "use -hash",
	"multipv": "batch sets it for each search",
}

type command func(ctx context.Context, args []string, w io.Writer) error

var commands = map[string]command{"scan": scan, "batch": batch, "match": match}

type batchArgs struct {
	sel    gamereview.Selection
	oracle gamereview.Oracle
	out    string
}

type matchArgs struct {
	paths  []string
	oracle gamereview.Oracle
	out    string
}

type oracleFlags struct {
	oracle      gamereview.Oracle
	optionTexts []string
}

type selectionFlags struct {
	out   *string
	since *string
	game  *string
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("gamereview: ")
	if err := interruptible(os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func interruptible(args []string, w io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return run(ctx, args, w)
}

func run(ctx context.Context, args []string, w io.Writer) error {
	if len(args) == 0 {
		return errCommand
	}
	c, ok := commands[args[0]]
	if !ok {
		return fmt.Errorf("%q: %w", args[0], errCommand)
	}
	return c(ctx, args[1:], w)
}

func scan(_ context.Context, args []string, w io.Writer) error {
	sel, out, err := parseScan(args)
	if err != nil {
		return err
	}
	n, err := gamereview.Scan(sel, out)
	if err != nil {
		return err
	}
	return report(w, "scanned", n)
}

func batch(ctx context.Context, args []string, w io.Writer) error {
	a, err := parseBatch(args)
	if err != nil {
		return err
	}
	n, err := gamereview.Batch(ctx, a.sel, &a.oracle, a.out)
	if err != nil {
		return err
	}
	return report(w, "reviewed", n)
}

func report(w io.Writer, verb string, n int) error {
	if _, err := fmt.Fprintf(w, "%s %d games\n", verb, n); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func parseScan(args []string) (gamereview.Selection, string, error) {
	flags := flag.NewFlagSet("scan", flag.ContinueOnError)
	s := addSelectionFlags(flags)
	if err := flags.Parse(args); err != nil {
		return gamereview.Selection{}, "", fmt.Errorf("parse flags: %w", err)
	}
	return s.selection(flags)
}

func match(ctx context.Context, args []string, w io.Writer) error {
	a, err := parseMatch(args)
	if err != nil {
		return err
	}
	n, err := gamereview.Match(ctx, a.paths, &a.oracle, a.out)
	if err != nil {
		return err
	}
	return report(w, "reviewed", n)
}

func parseBatch(args []string) (batchArgs, error) {
	flags := flag.NewFlagSet("batch", flag.ContinueOnError)
	s := addSelectionFlags(flags)
	of := addOracleFlags(flags)
	if err := flags.Parse(args); err != nil {
		return batchArgs{}, fmt.Errorf("parse flags: %w", err)
	}
	sel, out, err := s.selection(flags)
	if err != nil {
		return batchArgs{}, err
	}
	o, err := of.parsed()
	if err != nil {
		return batchArgs{}, err
	}
	return batchArgs{sel: sel, oracle: o, out: out}, nil
}

func parseMatch(args []string) (matchArgs, error) {
	flags := flag.NewFlagSet("match", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	out := flags.String("out", "", "new directory for games.tsv, moves.tsv and summary.tsv")
	of := addOracleFlags(flags)
	if err := flags.Parse(args); err != nil {
		return matchArgs{}, fmt.Errorf("parse flags: %w", err)
	}
	switch {
	case *out == "":
		return matchArgs{}, errOut
	case flags.NArg() == 0:
		return matchArgs{}, errInputs
	}
	o, err := of.parsed()
	if err != nil {
		return matchArgs{}, err
	}
	return matchArgs{paths: flags.Args(), oracle: o, out: *out}, nil
}

func addOracleFlags(flags *flag.FlagSet) *oracleFlags {
	of := &oracleFlags{}
	o := &of.oracle
	flags.StringVar(&o.Path, "oracle", "", "path of the reference UCI engine")
	flags.Uint64Var(&o.Nodes, "nodes", defaultNodes, "oracle nodes per position")
	flags.Uint64Var(&o.RecheckNodes, "recheck-nodes", defaultRecheckNodes, "oracle nodes per recheck of a flagged move")
	flags.IntVar(&o.Hash, "hash", defaultHash, "oracle hash in MiB per job")
	flags.IntVar(&o.Jobs, "jobs", defaultJobs, "oracle processes, one thread each")
	flags.Func("option", "oracle UCI option as Name=Value; repeatable", func(text string) error {
		of.optionTexts = append(of.optionTexts, text)
		return nil
	})
	return of
}

func (of *oracleFlags) parsed() (gamereview.Oracle, error) {
	o := of.oracle
	var err error
	o.Options, err = parseOptions(of.optionTexts)
	switch {
	case err != nil:
		return gamereview.Oracle{}, err
	case o.Path == "":
		return gamereview.Oracle{}, errOracle
	case o.Nodes == 0 || o.RecheckNodes == 0 || o.Hash < 1 || o.Jobs < 1:
		return gamereview.Oracle{}, errPositive
	}
	return o, nil
}

func parseOptions(texts []string) ([]gamereview.Option, error) {
	options := make([]gamereview.Option, 0, len(texts))
	for _, text := range texts {
		name, value, ok := strings.Cut(text, "=")
		if !ok || name == "" {
			return nil, fmt.Errorf("%w: %q", errOption, text)
		}
		if instead, owned := ownedOptions[strings.ToLower(name)]; owned {
			return nil, fmt.Errorf("%w: %s: %s", errOwned, name, instead)
		}
		options = append(options, gamereview.Option{Name: name, Value: value})
	}
	return options, nil
}

func addSelectionFlags(flags *flag.FlagSet) selectionFlags {
	flags.SetOutput(io.Discard)
	return selectionFlags{
		out:   flags.String("out", "", "new directory for games.tsv, moves.tsv, flags.tsv and summary.tsv"),
		since: flags.String("since", "", "only games started at or after this RFC 3339 time"),
		game:  flags.String("game", "", "only the game with this Lichess ID"),
	}
}

func (s selectionFlags) selection(flags *flag.FlagSet) (gamereview.Selection, string, error) {
	start, err := parseSince(*s.since)
	switch {
	case err != nil:
		return gamereview.Selection{}, "", err
	case *s.out == "":
		return gamereview.Selection{}, "", errOut
	case flags.NArg() == 0:
		return gamereview.Selection{}, "", errInputs
	}
	return gamereview.Selection{Paths: flags.Args(), Since: start, Game: *s.game}, *s.out, nil
}

func parseSince(text string) (time.Time, error) {
	if text == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return time.Time{}, fmt.Errorf("-since: %w", err)
	}
	return t, nil
}
