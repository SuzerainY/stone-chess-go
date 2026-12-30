package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/typeexamples"
	"github.com/SuzerainY/stone-chess-go/v2/internal/version"
)

const (
	examplesFileName = "examples.json"
	drawFileName     = "draw.json"
)

var errTypeExamplesUsage = errors.New("usage: training type-examples -out <new dir> -commit <draw commit> <games dir>")

type typeExamplesOptions struct {
	dir, out, commit string
}

func drawTypeExamples(args []string, stdout, stderr io.Writer) error {
	o, err := parseTypeExamplesOptions(args, stderr)
	if err != nil {
		return err
	}
	text, err := os.ReadFile(filepath.Join(o.dir, headerName))
	if err != nil {
		return err
	}
	header, err := readHeader(o.dir)
	if err != nil {
		return err
	}
	draw := typeexamples.NewDraw()
	if err := drawFromTrain(o.dir, &header.Recipe, draw); err != nil {
		return err
	}
	boards, err := draw.Boards()
	if err != nil {
		return err
	}
	h, err := examplesHeader(sha256Text(text), o.commit)
	if err != nil {
		return err
	}
	if err := o.write(&h, boards); err != nil {
		return err
	}
	_, err = io.WriteString(stdout, drawSummary(boards))
	return err
}

func parseTypeExamplesOptions(args []string, stderr io.Writer) (*typeExamplesOptions, error) {
	flags := flag.NewFlagSet("training type-examples", flag.ContinueOnError)
	flags.SetOutput(stderr)
	o := &typeExamplesOptions{}
	flags.StringVar(&o.out, "out", "", "new directory for examples.json and draw.json")
	flags.StringVar(&o.commit, "commit", "", "the commit of the code that draws")
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("parse flags: %w", err)
	}
	if o.out == "" || o.commit == "" || flags.NArg() != 1 {
		return nil, errTypeExamplesUsage
	}
	o.dir = flags.Arg(0)
	return o, refuseExisting(o.out)
}

func drawFromTrain(dir string, r *selfplay.Recipe, draw *typeexamples.Draw) error {
	selector, err := selectorFor(dir, r, netdata.Train)
	if err != nil {
		return err
	}
	record := uint64(0)
	return eachChunk(dir, r, func(games []selfplay.Game) error {
		for i := range games {
			g := typeexamples.Game{Number: games[i].Number, ID: games[i].ID(), Moves: games[i].Moves}
			selector.Select(&games[i], func(rec *netdata.Record) {
				draw.Add(record, &g, rec.Ply, rec.Position)
				record++
			})
		}
		return nil
	})
}

func examplesHeader(games, commit string) (typeexamples.Header, error) {
	list, err := positiontypes.ThisList()
	if err != nil {
		return typeexamples.Header{}, err
	}
	corpus, err := positiontypes.EmbeddedCorpus()
	if err != nil {
		return typeexamples.Header{}, err
	}
	hash := positiontypes.CorpusHash(corpus)
	return typeexamples.Header{
		List: list.Version, Fingerprint: list.Fingerprint, CorpusSHA256: hex.EncodeToString(hash[:]),
		GamesSHA256: games, SeedPatterns: typeexamples.SeedPatterns(), DrawCommit: commit,
	}, nil
}

func (o *typeExamplesOptions) write(h *typeexamples.Header, boards []typeexamples.Board) error {
	var examples, draw bytes.Buffer
	if err := typeexamples.WriteExamples(&examples, h, boards); err != nil {
		return err
	}
	if err := typeexamples.WriteDraw(&draw, h, version.String(), boards); err != nil {
		return err
	}
	if err := os.Mkdir(o.out, directoryMode); err != nil {
		return err
	}
	return errors.Join(
		writeFile(filepath.Join(o.out, examplesFileName), examples.Bytes()),
		writeFile(filepath.Join(o.out, drawFileName), draw.Bytes()),
	)
}

func drawSummary(boards []typeexamples.Board) string {
	drawn, fallbacks := 0, 0
	for i := range boards {
		if len(boards[i].Candidates) > 0 {
			drawn++
		}
		if boards[i].Fallback {
			fallbacks++
		}
	}
	return fmt.Sprintf("boards %d, drawn %d, fallbacks %d, shared games %d, shared positions %d\n", len(boards),
		drawn, fallbacks, len(typeexamples.SharedGames(boards)), len(typeexamples.SharedPositions(boards)))
}
