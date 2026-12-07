package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

var errArguments = errors.New("unexpected arguments")

func main() {
	log.SetFlags(0)
	log.SetPrefix("randommover: ")
	if err := run(os.Args[1:], os.Stdin, os.Stdout, time.Now); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, r io.Reader, w io.Writer, now func() time.Time) error {
	seed, err := parseSeed(args, now)
	if err != nil {
		return err
	}
	return newMover(r, w, seed).run()
}

func parseSeed(args []string, now func() time.Time) (uint64, error) {
	flags := flag.NewFlagSet("randommover", flag.ContinueOnError)
	seed := flags.Uint64("seed", uint64(now().UnixNano()), "seed for the move choices (default: the clock)")
	if err := flags.Parse(args); err != nil {
		return 0, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() > 0 {
		return 0, fmt.Errorf("%q: %w", flags.Args(), errArguments)
	}
	return *seed, nil
}
