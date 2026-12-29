package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/depthgain"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
)

const (
	leaveOutEvery   = 7
	deepScoreChange = 40
)

type depthGainFiles struct {
	games, shallow, deep, chosen string
	paired, leftOut              int
}

func newDepthGainFiles(t *testing.T) depthGainFiles {
	t.Helper()
	dir := t.TempDir()
	f := depthGainFiles{
		games: labelledGames(t), shallow: filepath.Join(dir, "shallow.bin"), deep: filepath.Join(dir, "deep.bin"),
		chosen: filepath.Join(dir, "chosen.txt"),
	}
	plain := filepath.Join(dir, "netdata")
	if err := writeNetDataOf(f.games, plain); err != nil {
		t.Fatal(err)
	}
	records := readBytes(t, filepath.Join(plain, netdata.Train.String()+netDataSuffix))
	var shallow, deep []byte
	for at := 0; at < len(records); at += netdata.BulletSize {
		if (at/netdata.BulletSize)%leaveOutEvery == 0 {
			f.leftOut++
			continue
		}
		b, err := netdata.ParseBullet(records[at : at+netdata.BulletSize])
		if err != nil {
			t.Fatal(err)
		}
		shallow = b.Append(shallow)
		b.Score += deepScoreChange
		deep = b.Append(deep)
		f.paired++
	}
	writeLabelFile(t, f.shallow, shallow)
	writeLabelFile(t, f.deep, deep)
	return f
}

func writeLabelFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, fileMode); err != nil {
		t.Fatal(err)
	}
}

func depthGain(f *depthGainFiles) (string, error) {
	var out strings.Builder
	err := run([]string{"depth-gain", "-shallow", f.shallow, "-deep", f.deep, "-chosen", f.chosen, f.games}, &out,
		io.Discard)
	return out.String(), err
}

func TestDepthGainHashesEveryInputAndPairsTheRelabelsRecords(t *testing.T) {
	f := newDepthGainFiles(t)
	report, err := depthGain(&f)
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := positiontags.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	types := fmt.Sprintf("position types %s %s\n", positiontags.Version, fingerprint)
	for _, line := range []string{
		types,
		fmt.Sprintf("games %x %s\n", sha256.Sum256(readBytes(t, filepath.Join(f.games, sumsName))), sumsName),
		fmt.Sprintf("shallow %x %s\n", sha256.Sum256(readBytes(t, f.shallow)), f.shallow),
		fmt.Sprintf("deep %x %s\n", sha256.Sum256(readBytes(t, f.deep)), f.deep),
		fmt.Sprintf("positions %d paired, %d left out by the relabel\n", f.paired, f.leftOut),
	} {
		if !strings.Contains(report, line) {
			t.Errorf("no %q in\n%s", line, report)
		}
	}
	if chosen := string(readBytes(t, f.chosen)); !strings.HasPrefix(chosen, types) {
		t.Fatalf("the chosen file does not start with the types' version and fingerprint:\n%s", chosen)
	}
}

func TestDepthGainRefusesAChosenFileThatExists(t *testing.T) {
	f := depthGainFiles{games: labelledGames(t), shallow: "s", deep: "d", chosen: filepath.Join(t.TempDir(), "chosen")}
	writeLabelFile(t, f.chosen, nil)
	if _, err := depthGain(&f); !errors.Is(err, errChosenExists) {
		t.Fatalf("err = %v, want %v", err, errChosenExists)
	}
}

func TestDepthGainRefusesGamesThatDifferFromTheirSums(t *testing.T) {
	f := newDepthGainFiles(t)
	f.games = copyOfRun(t, f.games)
	sums := filepath.Join(f.games, sumsName)
	writeLabelFile(t, sums, append(readBytes(t, sums), "0  games-999999.txt.gz\n"...))
	if _, err := depthGain(&f); !errors.Is(err, errGameSums) {
		t.Fatalf("err = %v, want %v", err, errGameSums)
	}
}

func TestDepthGainRefusesLabelsThatDoNotPair(t *testing.T) {
	f := newDepthGainFiles(t)
	shallow := readBytes(t, f.shallow)
	writeLabelFile(t, f.shallow, append(shallow, shallow[:netdata.BulletSize]...))
	writeLabelFile(t, f.deep, append(readBytes(t, f.deep), shallow[:netdata.BulletSize]...))
	if _, err := depthGain(&f); !errors.Is(err, depthgain.ErrUnpaired) {
		t.Fatalf("err = %v, want %v", err, depthgain.ErrUnpaired)
	}
}
