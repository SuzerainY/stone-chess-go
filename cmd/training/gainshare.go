package main

import (
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/depthgain"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
)

var (
	errGainShareUsage = errors.New(
		"usage: training gain-share -shallow <file> -deep <file> -chosen <depth-gain's chosen file> <games dir>")
	errOtherTypes  = errors.New("the chosen file is for another position types list")
	errUnknownType = errors.New("the chosen file names no type of this list")
)

func measureGainShare(args []string, stdout, stderr io.Writer) error {
	o, err := parseGainShareOptions(args, stderr)
	if err != nil {
		return err
	}
	types, err := typesHead()
	if err != nil {
		return err
	}
	file, err := os.ReadFile(o.chosen)
	if err != nil {
		return err
	}
	chosen, err := parseChosen(string(file), types)
	if err != nil {
		return fmt.Errorf("%s: %w", o.chosen, err)
	}
	info, err := os.Stat(o.shallow)
	if err != nil {
		return err
	}
	shares := depthgain.NewShares(chosen, int(info.Size()/netdata.BulletSize))
	head, err := pairLabels(&labelRun{name: "gain-share", types: types, options: o, sink: shares.Add})
	if err != nil {
		return err
	}
	head += fmt.Sprintf("chosen %x %s\n", sha256.Sum256(file), o.chosen)
	return shares.Analyse().Write(stdout, head)
}

func parseGainShareOptions(args []string, stderr io.Writer) (*depthGainOptions, error) {
	flags := flag.NewFlagSet("training gain-share", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var o depthGainOptions
	flags.StringVar(&o.shallow, "shallow", "", "the run's own labels, as training relabel copies them")
	flags.StringVar(&o.deep, "deep", "", "the same positions with deeper labels, from training relabel")
	flags.StringVar(&o.chosen, "chosen", "", "the chosen file depth-gain wrote")
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() != 1 || o.shallow == "" || o.deep == "" || o.chosen == "" {
		return nil, errGainShareUsage
	}
	o.dir = flags.Arg(0)
	return &o, nil
}

func parseChosen(file, types string) (positiontypes.Set, error) {
	names, ok := strings.CutPrefix(file, types)
	if !ok {
		return 0, errOtherTypes
	}
	var chosen positiontypes.Set
	for name := range strings.Lines(names) {
		tag, ok := positiontypes.TagNamed(strings.TrimSuffix(name, "\n"))
		if !ok {
			return 0, fmt.Errorf("%w: %q", errUnknownType, name)
		}
		chosen |= positiontypes.Set(1) << tag
	}
	return chosen, nil
}
