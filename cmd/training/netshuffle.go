package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
)

var (
	errNetShuffleUsage = errors.New("usage: training net-shuffle -seed <n> -out <new file> <bullet file>")
	errNotBoards       = errors.New("not a whole, non-empty number of bullet boards")
	errOutputExists    = errors.New("the output exists")
)

func shuffleNetData(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("training net-shuffle", flag.ContinueOnError)
	flags.SetOutput(stderr)
	seed := flags.Uint64("seed", 1, "seed of the order")
	out := flags.String("out", "", "new file for the shuffled positions")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *out == "" || flags.NArg() != 1 {
		return errNetShuffleUsage
	}
	if _, err := os.Stat(*out); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s: %w", *out, errors.Join(errOutputExists, err))
	}
	records, err := readBoards(flags.Arg(0))
	if err != nil {
		return err
	}
	netdata.Shuffle(records, *seed)
	if err := writeBoards(*out, records); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "shuffled %d positions with seed %d\n", len(records), *seed)
	return err
}

func readBoards(path string) ([][netdata.BulletSize]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open positions: %w", err)
	}
	records, err := boardsIn(f)
	if err := errors.Join(err, f.Close()); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return records, nil
}

func boardsIn(f *os.File) ([][netdata.BulletSize]byte, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat: %w", err)
	}
	if info.Size() == 0 || info.Size()%netdata.BulletSize != 0 {
		return nil, fmt.Errorf("%d bytes: %w", info.Size(), errNotBoards)
	}
	records := make([][netdata.BulletSize]byte, info.Size()/netdata.BulletSize)
	r := bufio.NewReader(f)
	for i := range records {
		if _, err := io.ReadFull(r, records[i][:]); err != nil {
			return nil, fmt.Errorf("position %d: %w", i, err)
		}
		if _, err := netdata.ParseBullet(records[i][:]); err != nil {
			return nil, fmt.Errorf("position %d: %w", i, err)
		}
	}
	return records, nil
}

func writeBoards(path string, records [][netdata.BulletSize]byte) error {
	f, err := os.OpenFile(path+partialSuffix, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return fmt.Errorf("create positions: %w", err)
	}
	w := bufio.NewWriter(f)
	for i := range records {
		if _, err := w.Write(records[i][:]); err != nil {
			return errors.Join(fmt.Errorf("write positions: %w", err), f.Close())
		}
	}
	if err := errors.Join(w.Flush(), f.Close()); err != nil {
		return fmt.Errorf("write positions: %w", err)
	}
	if err := os.Rename(path+partialSuffix, path); err != nil {
		return fmt.Errorf("finish positions: %w", err)
	}
	return nil
}
