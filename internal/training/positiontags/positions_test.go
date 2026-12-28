package positiontags

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/SuzerainY/stone-chess-go/internal/board"
)

const (
	fenPlacement = iota
	fenSide
	fenCastling
	fenEnPassant
)

var laterTags = []string{"trapped-piece", "hanging-piece"}

type example struct {
	tag    string
	member bool
	fen    string
}

func mustParse(t testing.TB, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatalf("parse %q: %v", fen, err)
	}
	return p
}

func readExamples(t testing.TB, name string) []example {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	var examples []example
	for lines := bufio.NewScanner(f); lines.Scan(); {
		cells := strings.Split(lines.Text(), "|")
		if len(cells) != 3 || (cells[1] != "in" && cells[1] != "out") {
			t.Fatalf("%s: malformed line %q", name, lines.Text())
		}
		examples = append(examples, example{cells[0], cells[1] == "in", cells[2]})
	}
	return examples
}

func allExamples(t *testing.T) []example {
	t.Helper()
	return append(readExamples(t, "cases.txt"), readExamples(t, "context-cases.txt")...)
}

func colourFlipped(fen string) string {
	fields := strings.Fields(fen)
	ranks := strings.Split(fields[fenPlacement], "/")
	slices.Reverse(ranks)
	fields[fenPlacement] = swapCase(strings.Join(ranks, "/"))
	fields[fenSide] = map[string]string{"w": "b", "b": "w"}[fields[fenSide]]
	fields[fenCastling], fields[fenEnPassant] = "-", "-"
	return strings.Join(fields, " ")
}

func fileMirrored(fen string) string {
	fields := strings.Fields(fen)
	ranks := strings.Split(fields[fenPlacement], "/")
	for i, rank := range ranks {
		runes := []rune(rank)
		slices.Reverse(runes)
		ranks[i] = string(runes)
	}
	fields[fenPlacement] = strings.Join(ranks, "/")
	fields[fenCastling], fields[fenEnPassant] = "-", "-"
	return strings.Join(fields, " ")
}

func hiddenStateCleared(fen string) string {
	fields := strings.Fields(fen)
	fields[fenCastling], fields[fenEnPassant] = "-", "-"
	return strings.Join(fields, " ")
}

func swapCase(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsUpper(r) {
			return unicode.ToLower(r)
		}
		return unicode.ToUpper(r)
	}, s)
}

func tagNamed(name string) (Tag, bool) {
	for t := range NumTags {
		if t.String() == name {
			return t, true
		}
	}
	return NumTags, false
}

func TestColourFlippedSwapsTheColoursAndTheSideToMove(t *testing.T) {
	got := colourFlipped("4k3/8/8/8/8/8/4P3/R3K3 w Q - 0 1")
	if want := "r3k3/4p3/8/8/8/8/8/4K3 b - - 0 1"; got != want {
		t.Errorf("colourFlipped = %q, want %q", got, want)
	}
}

func TestFileMirroredReversesEachRank(t *testing.T) {
	got := fileMirrored("4k3/8/8/8/8/8/4P3/R3K3 w Q - 0 1")
	if want := "3k4/8/8/8/8/8/3P4/3K3R w - - 0 1"; got != want {
		t.Errorf("fileMirrored = %q, want %q", got, want)
	}
}
