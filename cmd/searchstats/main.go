package main

import (
	"errors"
	"io"
	"log"
	"os"

	"github.com/SuzerainY/stone-chess-go/v2/internal/searchstats"
)

var errUsage = errors.New("usage: searchstats")

func main() {
	log.SetFlags(0)
	log.SetPrefix("searchstats: ")
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, w io.Writer) error {
	if len(args) != 0 {
		return errUsage
	}
	return searchstats.Run(w)
}
