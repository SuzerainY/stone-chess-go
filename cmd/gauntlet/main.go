package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/gauntlet"
)

const prepareArgs = 3

var (
	errCommand = errors.New("want a command: prepare")
	errPrepare = errors.New("want prepare <engines.tsv> <stone-exe> <args-dir>")
)

type command func(ctx context.Context, args []string, w io.Writer) error

var commands = map[string]command{"prepare": prepare}

func main() {
	log.SetFlags(0)
	log.SetPrefix("gauntlet: ")
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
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

func prepare(ctx context.Context, args []string, w io.Writer) error {
	if len(args) != prepareArgs {
		return errPrepare
	}
	slugs, err := gauntlet.Prepare(ctx, args[0], args[1], args[2])
	if err != nil {
		return err
	}
	return printSlugs(w, slugs)
}

func printSlugs(w io.Writer, slugs []string) error {
	if _, err := io.WriteString(w, strings.Join(slugs, "\n")+"\n"); err != nil {
		return fmt.Errorf("write slugs: %w", err)
	}
	return nil
}
