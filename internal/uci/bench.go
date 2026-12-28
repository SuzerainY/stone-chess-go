package uci

import (
	"errors"
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/bench"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

var errBench = errors.New("want bench [<hash MB>]")

func (e *Engine) bench(args []string) {
	r, err := runBench(args)
	if err != nil {
		e.send("info string bench failed: " + err.Error())
		return
	}
	e.send(r.String())
}

func runBench(args []string) (bench.Result, error) {
	mb, err := parseBenchHash(args)
	if err != nil {
		return bench.Result{}, err
	}
	return bench.Run(mb)
}

func parseBenchHash(args []string) (int, error) {
	switch {
	case len(args) == 0:
		return search.DefaultHashMB, nil
	case len(args) > 1:
		return 0, fmt.Errorf("%q: %w", strings.Join(args, " "), errBench)
	}
	return hashOption.parse(args[0])
}
