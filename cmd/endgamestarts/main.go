package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/endgamestarts"
)

const (
	defaultStarts = 50
	defaultSeed   = 1
)

var (
	errEnding    = errors.New("want krk or kqk")
	errCount     = fmt.Errorf("want 1 to %d starts", endgamestarts.MaxStarts)
	errArguments = errors.New("unexpected arguments")
	endingPieces = map[string]chess.PieceType{"krk": chess.Rook, "kqk": chess.Queen}
)

type request struct {
	seed  uint64
	n     int
	piece chess.PieceType
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("endgamestarts: ")
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, w io.Writer) error {
	r, err := parseRequest(args)
	if err != nil {
		return err
	}
	starts := endgamestarts.Generate(r.seed, r.n, r.piece)
	if _, err := io.WriteString(w, strings.Join(starts, "\n")+"\n"); err != nil {
		return fmt.Errorf("write starts: %w", err)
	}
	return nil
}

func parseRequest(args []string) (request, error) {
	flags := flag.NewFlagSet("endgamestarts", flag.ContinueOnError)
	ending := flags.String("ending", "", "krk or kqk")
	n := flags.Int("n", defaultStarts, "number of starts")
	seed := flags.Uint64("seed", defaultSeed, "seed for the placements")
	if err := flags.Parse(args); err != nil {
		return request{}, fmt.Errorf("parse flags: %w", err)
	}
	piece, known := endingPieces[*ending]
	switch {
	case flags.NArg() > 0:
		return request{}, fmt.Errorf("%q: %w", flags.Args(), errArguments)
	case !known:
		return request{}, fmt.Errorf("ending %q: %w", *ending, errEnding)
	case *n < 1 || *n > endgamestarts.MaxStarts:
		return request{}, fmt.Errorf("%d starts: %w", *n, errCount)
	}
	return request{seed: *seed, n: *n, piece: piece}, nil
}
