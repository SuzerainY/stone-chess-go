package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
)

type command struct {
	name string
	run  func(args []string, stdout, stderr io.Writer) error
}

var errUsage = errors.New(
	"usage: training book|book-check|games|games-summary|games-pgn|label-replay|labels-summary|attack-starts|" +
		"positions|netdata|net-shuffle|relabel|texel-k|texel-fit|shelter-residuals|residuals|" +
		"imbalance-positions|imbalance-label|imbalance-topup|imbalance-probe|" +
		"drawn-positions|drawn-label|drawn-probe|tag-report|tag-corpus [arguments]")

var commands = []command{
	{"book", makeBook},
	{"book-check", checkBook},
	{"games", playGames},
	{"games-summary", summariseGames},
	{"games-pgn", writeGamesPGN},
	{"label-replay", replayLabels},
	{"labels-summary", summariseLabels},
	{"attack-starts", drawAttackStarts},
	{"positions", samplePositions},
	{"netdata", writeNetData},
	{"net-shuffle", shuffleNetData},
	{"relabel", relabelNetData},
	{"texel-k", fitK},
	{"texel-fit", fitWeights},
	{"shelter-residuals", checkShelter},
	{"residuals", checkResiduals},
	{"imbalance-positions", collectImbalances},
	{"imbalance-label", labelImbalances},
	{"imbalance-topup", topUpImbalances},
	{"imbalance-probe", probeImbalances},
	{"drawn-positions", collectDrawnEndings},
	{"drawn-label", labelDrawnEndings},
	{"drawn-probe", probeDrawnEndings},
	{"tag-report", reportTags},
	{"tag-corpus", drawTagCorpus},
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("training: ")
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	i := slices.IndexFunc(commands, func(c command) bool { return c.name == args[0] })
	if i < 0 {
		return fmt.Errorf("%q: %w", args[0], errUsage)
	}
	return commands[i].run(args[1:], stdout, stderr)
}
