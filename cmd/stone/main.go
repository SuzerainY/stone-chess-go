package main

import (
	"io"
	"log"
	"os"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/uci"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("stone: ")
	if err := uci.New(input(os.Args[1:]), os.Stdout).Run(); err != nil {
		log.Fatal(err)
	}
}

func input(args []string) io.Reader {
	if len(args) == 0 {
		return os.Stdin
	}
	return strings.NewReader(strings.Join(args, " ") + "\nquit\n")
}
