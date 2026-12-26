package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

type startsRunFiles struct {
	games, starts string
}

var (
	sharedRunsRoot  = sync.OnceValues(func() (string, error) { return os.MkdirTemp("", "training-runs-") })
	sharedRun       = sync.OnceValues(playRun)
	sharedStartsRun = sync.OnceValues(playStartsRun)
	sharedLabelled  = sync.OnceValues(playLabelledRun)
)

func TestMain(m *testing.M) {
	if os.Getenv(fakeReferenceEnv) != "" {
		if err := runFakeReference(); err != nil {
			fmt.Fprintln(os.Stderr, "fake reference:", err)
		}
		return
	}
	m.Run()
	root, err := sharedRunsRoot()
	if err == nil {
		err = os.RemoveAll(root)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "remove the shared runs:", err)
	}
}

func playedRunArgs(dir string) []string {
	return []string{"games", "-out", dir, "-games", "1000", "-nodes", "20", "-ply-cap", "200", "-workers", "4"}
}

func startsRunArgs(dir string) []string {
	return append(playedRunArgs(dir), "-seed", "2")
}

func playRun() (string, error) {
	root, err := sharedRunsRoot()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "games")
	return dir, run(playedRunArgs(dir), io.Discard, io.Discard)
}

func playLabelledRun() (string, error) {
	root, err := sharedRunsRoot()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "labelled-games")
	return dir, run(append(playedRunArgs(dir), "-soft-nodes", "10"), io.Discard, io.Discard)
}

func playStartsRun() (startsRunFiles, error) {
	root, err := sharedRunsRoot()
	if err != nil {
		return startsRunFiles{}, err
	}
	files := startsRunFiles{games: filepath.Join(root, "games-from-starts"), starts: filepath.Join(root, "starts.txt")}
	text, err := startsText(halfAChunk, testStartLines...)
	if err != nil {
		return startsRunFiles{}, err
	}
	if err := os.WriteFile(files.starts, []byte(text), fileMode); err != nil {
		return startsRunFiles{}, err
	}
	args := append(startsRunArgs(files.games), "-starts", files.starts)
	return files, run(args, io.Discard, io.Discard)
}

func playedGames(t *testing.T) string {
	t.Helper()
	dir, err := sharedRun()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func labelledGames(t *testing.T) string {
	t.Helper()
	dir, err := sharedLabelled()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func playedStartsRun(t *testing.T) startsRunFiles {
	t.Helper()
	files, err := sharedStartsRun()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func copyOfRun(t *testing.T, dir string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), filepath.Base(dir))
	if err := os.CopyFS(dst, os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	return dst
}
