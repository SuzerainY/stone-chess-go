package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/gamereview"
)

var (
	errCommand = errors.New("want a command: scan")
	errOut     = errors.New("-out is required")
	errInputs  = errors.New("want at least one PGN file or directory")
)

type command func(args []string, w io.Writer) error

var commands = map[string]command{"scan": scan}

func main() {
	log.SetFlags(0)
	log.SetPrefix("gamereview: ")
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, w io.Writer) error {
	if len(args) == 0 {
		return errCommand
	}
	c, ok := commands[args[0]]
	if !ok {
		return fmt.Errorf("%q: %w", args[0], errCommand)
	}
	return c(args[1:], w)
}

func scan(args []string, w io.Writer) error {
	sel, out, err := parseScan(args)
	if err != nil {
		return err
	}
	n, err := gamereview.Scan(sel, out)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "scanned %d games\n", n); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func parseScan(args []string) (gamereview.Selection, string, error) {
	flags := flag.NewFlagSet("scan", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	out := flags.String("out", "", "new directory for games.tsv, moves.tsv, flags.tsv and summary.tsv")
	since := flags.String("since", "", "only games started at or after this RFC 3339 time")
	game := flags.String("game", "", "only the game with this Lichess ID")
	if err := flags.Parse(args); err != nil {
		return gamereview.Selection{}, "", fmt.Errorf("parse flags: %w", err)
	}
	start, err := parseSince(*since)
	switch {
	case err != nil:
		return gamereview.Selection{}, "", err
	case *out == "":
		return gamereview.Selection{}, "", errOut
	case flags.NArg() == 0:
		return gamereview.Selection{}, "", errInputs
	}
	return gamereview.Selection{Paths: flags.Args(), Since: start, Game: *game}, *out, nil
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
