package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/SuzerainY/stone-chess-go/internal/training/positions"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

const (
	defaultStartsPerPool = 7_500
	defaultStartsSeed    = 1
)

var (
	errStartsUsage   = errors.New("usage: training attack-starts -out <new file> [-per-pool n] [-seed n] <games dir>")
	errStartsPerPool = errors.New("want -per-pool of at least 1")
	errNoStarts      = errors.New("no game gave a start")
)

func drawAttackStarts(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("training attack-starts", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "", "new file for the starts")
	perPool := flags.Int("per-pool", defaultStartsPerPool, "starts drawn from each pool")
	seed := flags.Uint64("seed", defaultStartsSeed, "seed of the draw")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *out == "" || flags.NArg() != 1 {
		return errStartsUsage
	}
	if *perPool < 1 {
		return errStartsPerPool
	}
	head, candidates, err := attackCandidates(flags.Arg(0))
	if err != nil {
		return err
	}
	head.Seed, head.PerPool = *seed, *perPool
	drawn := positions.DrawStarts(candidates, *perPool, *seed)
	if len(drawn) == 0 {
		return errNoStarts
	}
	if err := writeNewFile(*out, positions.FormatStarts(&head, drawn)); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "candidates %s\ndrawn %s\n", poolCounts(candidates), poolCounts(drawn))
	return err
}

func attackCandidates(dir string) (positions.StartsHead, []positions.Start, error) {
	text, err := os.ReadFile(filepath.Join(dir, headerName))
	if err != nil {
		return positions.StartsHead{}, nil, fmt.Errorf("read the header: %w", err)
	}
	header, err := selfplay.ParseHeader(string(text))
	if err != nil {
		return positions.StartsHead{}, nil, fmt.Errorf("read the header: %w", err)
	}
	if !chunkExists(dir, 0) {
		return positions.StartsHead{}, nil, errNoGames
	}
	var candidates []positions.Start
	for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
		games, err := readChunk(dir, &header.Recipe, chunk)
		if err != nil {
			return positions.StartsHead{}, nil, err
		}
		candidates = appendAttacks(candidates, games, &header.Recipe)
	}
	sum := sha256.Sum256(text)
	return positions.StartsHead{Games: hex.EncodeToString(sum[:]), Nodes: header.Recipe.Nodes}, candidates, nil
}

func appendAttacks(candidates []positions.Start, games []selfplay.Game, r *selfplay.Recipe) []positions.Start {
	for i := range games {
		if s, ok := positions.FirstAttack(&games[i], r); ok {
			candidates = append(candidates, s)
		}
	}
	return candidates
}

func poolCounts(starts []positions.Start) string {
	var counts [positions.NumPools]int
	for i := range starts {
		counts[starts[i].Pool]++
	}
	return fmt.Sprintf("%v %d %v %d", positions.OppositeWings, counts[positions.OppositeWings],
		positions.ThinShield, counts[positions.ThinShield])
}

func writeNewFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return fmt.Errorf("create a new file: %w", err)
	}
	if _, err := f.WriteString(text); err != nil {
		return errors.Join(fmt.Errorf("write %s: %w", filepath.Base(path), err), f.Close())
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	return nil
}
