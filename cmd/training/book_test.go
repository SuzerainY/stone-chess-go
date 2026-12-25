package main

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/training/openings"
)

var errClosed = errors.New("closed")

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) {
	return 0, errClosed
}

func TestDefaultsAreThePublishedBook(t *testing.T) {
	got, err := parseBookRequest([]string{"-out", "dir"}, io.Discard)
	want := bookRequest{
		dir: "dir", lines: 500_000, workers: runtime.NumCPU(),
		recipe: openings.Recipe{Seed: 1, Margin: 50, FirstPlyNodes: 200_000, FirstPlyWindow: 30, FinalNodes: 5_000},
	}
	if err != nil || got != want {
		t.Fatalf("parseBookRequest = %+v, %v, want %+v", got, err, want)
	}
}

func TestBadBookRequestsAreRejected(t *testing.T) {
	tests := []struct {
		args string
		want error
	}{
		{"", errNoDirectory},
		{"-out d extra", errArguments},
		{"-out d -lines 0", errLines},
		{"-out d -lines 1000001", errLines},
		{"-out d -margin -1", errMargin},
		{"-out d -margin 101", errMargin},
		{"-out d -first-ply-nodes 0", errFirstPlyNodes},
		{"-out d -first-ply-nodes 10000001", errFirstPlyNodes},
		{"-out d -first-ply-window 0", errFirstPlyWindow},
		{"-out d -first-ply-window 101", errFirstPlyWindow},
		{"-out d -candidate-nodes 10000001", errCandidateNodes},
		{"-out d -final-nodes 0", errFinalNodes},
		{"-out d -final-nodes 10000001", errFinalNodes},
		{"-out d -workers 0", errWorkers},
		{"-out d -workers 1025", errWorkers},
	}
	for _, tt := range tests {
		if _, err := parseBookRequest(strings.Fields(tt.args), io.Discard); !errors.Is(err, tt.want) {
			t.Errorf("%q: %v, want %v", tt.args, err, tt.want)
		}
	}
	if _, err := parseBookRequest([]string{"-seed", "x"}, io.Discard); err == nil {
		t.Error("a seed that is no number is accepted")
	}
}

func TestBadCheckRequestsAreRejected(t *testing.T) {
	if _, err := parseCheckRequest([]string{"-workers", "0", "d"}, io.Discard); !errors.Is(err, errWorkers) {
		t.Errorf("no workers: %v, want %v", err, errWorkers)
	}
	if _, err := parseCheckRequest([]string{"a", "b"}, io.Discard); !errors.Is(err, errCheckUsage) {
		t.Errorf("two directories: %v, want %v", err, errCheckUsage)
	}
	if _, err := parseCheckRequest([]string{"-final-nodes", "0", "d"}, io.Discard); !errors.Is(err, errFinalNodes) {
		t.Errorf("no final nodes: %v, want %v", err, errFinalNodes)
	}
}

func TestBookCheckSearchesFinalPositionsWithTheNodesItIsGiven(t *testing.T) {
	got, err := parseCheckRequest([]string{"-final-nodes", "200000", "d"}, io.Discard)
	if err != nil || got.finalNodes != 200_000 {
		t.Fatalf("parseCheckRequest = %+v, %v, want 200000 final nodes", got, err)
	}
	if got, err := parseCheckRequest([]string{"d"}, io.Discard); err != nil || got.finalNodes != defaultFinalNodes {
		t.Fatalf("parseCheckRequest = %+v, %v, want %d final nodes", got, err, defaultFinalNodes)
	}
}

func TestSampledCandidatesAndFinalNodesEnterTheRecipe(t *testing.T) {
	args := []string{"-out", "d", "-candidate-nodes", "20000", "-final-nodes", "200000"}
	got, err := parseBookRequest(args, io.Discard)
	if err != nil || got.recipe.CandidateNodes != 20_000 || got.recipe.FinalNodes != 200_000 {
		t.Fatalf("parseBookRequest = %+v, %v, want 20000 candidate and 200000 final nodes", got, err)
	}
}

func TestAMadeBookIsWrittenAndChecked(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "book")
	var progress, statistics strings.Builder
	args := []string{"book", "-out", dir, "-lines", "2", "-first-ply-nodes", "1000", "-workers", "2"}
	if err := run(args, io.Discard, &progress); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(progress.String(), "2 of 2 lines, ") {
		t.Errorf("progress %q doesn't end with both lines", progress.String())
	}
	err := run([]string{"book-check", dir}, &statistics, io.Discard)
	if err == nil || errors.Is(err, errSums) || !strings.HasPrefix(statistics.String(), "lines: 2\n") {
		t.Errorf("two lines can't hold four first moves, but the check gives %v and %q", err, statistics.String())
	}
}

func TestChangedFilesAreRefused(t *testing.T) {
	book := openings.Files{UCI: "e2e4 e7e5\n", PGN: "pgn\n", EPD: "epd\n"}
	for _, name := range []string{uciName, pgnName, epdName, sumsName} {
		dir := t.TempDir()
		if err := writeBook(dir, book); err != nil {
			t.Fatal(err)
		}
		if got, err := readBook(dir); err != nil || got != book {
			t.Fatalf("read back %q, %v, want %q", got, err, book)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("changed\n"), fileMode); err != nil {
			t.Fatal(err)
		}
		if _, err := readBook(dir); !errors.Is(err, errSums) {
			t.Errorf("a changed %s gives %v, want %v", name, err, errSums)
		}
	}
}

func TestSumsAreWrittenAsSha256sumWritesThem(t *testing.T) {
	const empty = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	want := empty + "  " + uciName + "\n" + empty + "  " + pgnName + "\n" + empty + "  " + epdName + "\n"
	if got := sums(openings.Files{}); got != want {
		t.Fatalf("sums of empty files are %q, want %q", got, want)
	}
}

func TestAMissingBookIsReported(t *testing.T) {
	if err := run([]string{"book-check", t.TempDir()}, io.Discard, io.Discard); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("an empty directory gives %v, want %v", err, fs.ErrNotExist)
	}
}

func TestMakingStopsWhenProgressCannotBeWritten(t *testing.T) {
	args := []string{"book", "-out", t.TempDir(), "-lines", "1", "-first-ply-nodes", "1000"}
	err := run(args, io.Discard, closedWriter{})
	if !errors.Is(err, errClosed) {
		t.Fatalf("a closed log gives %v, want %v", err, errClosed)
	}
}
