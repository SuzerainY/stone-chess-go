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

	"github.com/SuzerainY/stone-chess-go/v2/internal/regression"
)

var (
	errEngine = errors.New("-engine is required")
	errSuite  = errors.New("want one suite file")
)

type request struct {
	engine string
	suite  string
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("regression: ")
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
	r, err := parseRequest(args)
	if err != nil {
		return err
	}
	text, err := os.ReadFile(r.suite)
	if err != nil {
		return fmt.Errorf("read suite: %w", err)
	}
	suite, err := regression.ParseSuite(string(text))
	if err != nil {
		return fmt.Errorf("parse %s: %w", r.suite, err)
	}
	results, err := regression.Run(ctx, r.engine, suite)
	if err != nil {
		return err
	}
	return regression.WriteReport(w, results)
}

func parseRequest(args []string) (request, error) {
	flags := flag.NewFlagSet("regression", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	engine := flags.String("engine", "", "path of the Stone binary to run")
	if err := flags.Parse(args); err != nil {
		return request{}, fmt.Errorf("parse flags: %w", err)
	}
	switch {
	case *engine == "":
		return request{}, errEngine
	case flags.NArg() != 1:
		return request{}, fmt.Errorf("%q: %w", flags.Args(), errSuite)
	}
	return request{engine: *engine, suite: flags.Arg(0)}, nil
}
