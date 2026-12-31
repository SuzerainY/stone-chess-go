package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
)

type benchNodes func() (uint64, error)

type command struct {
	name string
	run  func(args []string, stdout, stderr io.Writer) error
}

var errUsage = errors.New(
	"usage: training book|book-check|games|games-summary|games-pgn|label-replay|labels-summary|" +
		"netdata|net-shuffle|relabel|" +
		"imbalance-positions|imbalance-label|imbalance-topup|imbalance-probe|" +
		"drawn-positions|drawn-label|drawn-probe|tag-report|depth-gain|gain-share|tag-corpus|type-examples|" +
		"type-counts [arguments]")

func commands(nodes benchNodes) []command {
	return []command{
		{"book", makeBook},
		{"book-check", checkBook},
		{"games", nodes.playGames},
		{"games-summary", summariseGames},
		{"games-pgn", writeGamesPGN},
		{"label-replay", nodes.replayLabels},
		{"labels-summary", summariseLabels},
		{"netdata", writeNetData},
		{"net-shuffle", shuffleNetData},
		{"relabel", nodes.relabelNetData},
		{"imbalance-positions", collectImbalances},
		{"imbalance-label", labelImbalances},
		{"imbalance-topup", topUpImbalances},
		{"imbalance-probe", probeImbalances},
		{"drawn-positions", collectDrawnEndings},
		{"drawn-label", labelDrawnEndings},
		{"drawn-probe", probeDrawnEndings},
		{"tag-report", reportTags},
		{"depth-gain", measureDepthGain},
		{"gain-share", measureGainShare},
		{"tag-corpus", drawTagCorpus},
		{"type-examples", drawTypeExamples},
		{"type-counts", countTypes},
	}
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("training: ")
	if err := runTool(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		log.Fatal(err)
	}
}

func runTool(args []string, stdout, stderr io.Writer) error {
	return runWith(engineBench, args, stdout, stderr)
}

func runWith(nodes benchNodes, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	all := commands(nodes)
	i := slices.IndexFunc(all, func(c command) bool { return c.name == args[0] })
	if i < 0 {
		return fmt.Errorf("%q: %w", args[0], errUsage)
	}
	return all[i].run(args[1:], stdout, stderr)
}
