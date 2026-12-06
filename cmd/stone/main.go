// Command stone is the Stone chess engine.
//
// Run without arguments it speaks UCI on stdin and stdout.
// "stone bench" runs the fixed benchmark and exits.
package main

import (
	"fmt"
	"os"

	"github.com/SuzerainY/stone-chess-go/internal/bench"
	"github.com/SuzerainY/stone-chess-go/internal/uci"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "bench" {
		bench.Write(os.Stdout, bench.Run())
		return
	}
	if err := uci.New(os.Stdin, os.Stdout).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "stone:", err)
		os.Exit(1)
	}
}
