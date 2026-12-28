package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
)

func shuffleOf(t *testing.T, in, out, seed string) error {
	t.Helper()
	return run([]string{"net-shuffle", "-seed", seed, "-out", out, in}, io.Discard, io.Discard)
}

func boardsOf(data []byte) []string {
	boards := make([]string, 0, len(data)/netdata.BulletSize)
	for at := 0; at < len(data); at += netdata.BulletSize {
		boards = append(boards, string(data[at:at+netdata.BulletSize]))
	}
	return boards
}

func netDataTrainFile(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "netdata")
	if err := writeNetDataOf(labelledGames(t), dir); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, netdata.Train.String()+netDataSuffix)
}

func TestNetShuffleWritesItsInputsPositionsInTheSeedsOrder(t *testing.T) {
	in := netDataTrainFile(t)
	dir := t.TempDir()
	first, again, other := filepath.Join(dir, "1.bin"), filepath.Join(dir, "1-again.bin"), filepath.Join(dir, "2.bin")
	for _, c := range []struct{ out, seed string }{{first, "1"}, {again, "1"}, {other, "2"}} {
		if err := shuffleOf(t, in, c.out, c.seed); err != nil {
			t.Fatal(err)
		}
	}
	original, shuffled := boardsOf(readBytes(t, in)), boardsOf(readBytes(t, first))
	if slices.Equal(original, shuffled) {
		t.Fatalf("%d positions kept their order", len(original))
	}
	if !bytes.Equal(readBytes(t, first), readBytes(t, again)) {
		t.Fatal("two shuffles with seed 1 wrote different files")
	}
	if bytes.Equal(readBytes(t, first), readBytes(t, other)) {
		t.Fatal("seeds 1 and 2 wrote the same file")
	}
	slices.Sort(original)
	slices.Sort(shuffled)
	if !slices.Equal(original, shuffled) {
		t.Fatal("the shuffled file's positions are not its input's")
	}
	if partial, err := filepath.Glob(filepath.Join(dir, "*"+partialSuffix)); err != nil || len(partial) != 0 {
		t.Fatalf("left %v (%v)", partial, err)
	}
}

func TestNetShuffleRefusesAnOutputThatExists(t *testing.T) {
	in := netDataTrainFile(t)
	out := filepath.Join(t.TempDir(), "shuffled.bin")
	if err := os.WriteFile(out, []byte("kept"), fileMode); err != nil {
		t.Fatal(err)
	}
	if err := shuffleOf(t, in, out, "1"); !errors.Is(err, errOutputExists) {
		t.Fatalf("got %v, want %v", err, errOutputExists)
	}
	if got := string(readBytes(t, out)); got != "kept" {
		t.Fatalf("the existing file now holds %q", got)
	}
}

func TestNetShuffleRefusesAFileThatIsNotBulletBoards(t *testing.T) {
	dir := t.TempDir()
	board := readBytes(t, netDataTrainFile(t))[:netdata.BulletSize]
	broken := slices.Clone(board)
	broken[len(broken)-1] = 1
	for _, c := range []struct {
		name string
		data []byte
		want error
	}{
		{"empty", nil, errNotBoards},
		{"cut short", board[:netdata.BulletSize-1], errNotBoards},
		{"a board and a half", append(slices.Clone(board), board[:netdata.BulletSize/2]...), errNotBoards},
		{"a spare byte set", append(slices.Clone(board), broken...), netdata.ErrBullet},
	} {
		in := filepath.Join(dir, strings.ReplaceAll(c.name, " ", "-")+".bin")
		if err := os.WriteFile(in, c.data, fileMode); err != nil {
			t.Fatal(err)
		}
		out := in + ".shuffled"
		if err := shuffleOf(t, in, out, "1"); !errors.Is(err, c.want) {
			t.Fatalf("%s: got %v, want %v", c.name, err, c.want)
		}
		if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s: wrote %s (%v)", c.name, out, err)
		}
	}
}

func TestNetShuffleNeedsOneInputAndAnOutput(t *testing.T) {
	for _, args := range [][]string{{"net-shuffle"}, {"net-shuffle", "in.bin"}, {"net-shuffle", "-out", "x.bin"}} {
		if err := run(args, io.Discard, io.Discard); !errors.Is(err, errNetShuffleUsage) {
			t.Fatalf("%v: got %v, want %v", args, err, errNetShuffleUsage)
		}
	}
}
