package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/SuzerainY/stone-chess-go/v2/internal/pgoclean"
)

const (
	usage       = "usage: pgoclean <in.pprof> <out.pgo>"
	profileMode = 0o644
)

var errUsage = errors.New(usage)

func main() {
	log.SetFlags(0)
	log.SetPrefix("pgoclean: ")
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) != 2 {
		return errUsage
	}
	in, err := os.ReadFile(args[0])
	if err != nil {
		return fmt.Errorf("read profile: %w", err)
	}
	var out bytes.Buffer
	if err := pgoclean.Clean(bytes.NewReader(in), &out); err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	if err := os.WriteFile(args[1], out.Bytes(), profileMode); err != nil {
		return fmt.Errorf("write profile: %w", err)
	}
	return nil
}
