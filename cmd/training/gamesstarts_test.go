package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positions"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const halfAChunk = selfplay.GamesPerChunk / 2

const longStart = "g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1 f6g8 g1f3 g8f6"

var testStartLines = []string{"e2e4 e7e5 g1f3 b8c6", "d2d4 d7d5 c2c4"}

func startsText(count int, lines ...string) (string, error) {
	starts := make([]positions.Start, count)
	for i := range starts {
		line := lines[i%len(lines)]
		s, err := positions.ParseStart(fmt.Sprintf("O %d %d 0 %s", i, len(strings.Fields(line)), line))
		if err != nil {
			return "", err
		}
		starts[i] = s
	}
	head := positions.StartsHead{Games: "test", Nodes: 1, Seed: 1, PerPool: count}
	return positions.FormatStarts(&head, starts), nil
}

func writeStarts(t *testing.T, count int, lines ...string) string {
	t.Helper()
	text, err := startsText(count, lines...)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "starts.txt")
	if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAStartsRunNamesItsStartsAndPlaysHalfItsGamesFromThem(t *testing.T) {
	played := playedStartsRun(t)
	dir := copyOfRun(t, played.games)
	header, err := readHeader(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := selfplay.StartSet{SHA256: sha256Text([]byte(readText(t, played.starts))), Count: halfAChunk}
	if header.Recipe.Starts != want {
		t.Errorf("header names starts %+v, want %+v", header.Recipe.Starts, want)
	}
	games, err := readChunk(dir, &header.Recipe, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := range games {
		if g := &games[i]; !beganAsTheRecipeSays(g, &header.Recipe) {
			t.Fatalf("game %d: %d starts, %d unsearched plies, moves %v", g.Number, g.Starts, g.Prefix(), uciMoves(g))
		}
	}
	if err := run(startsRunArgs(dir), io.Discard, io.Discard); !errors.Is(err, errOtherRun) {
		t.Errorf("the same run without its starts: %v, want %v", err, errOtherRun)
	}
}

func beganAsTheRecipeSays(g *selfplay.Game, r *selfplay.Recipe) bool {
	if !r.Attacking(g.Number) {
		return g.Prefix() == r.OrdinaryPlies(g.Number)
	}
	line := strings.Fields(testStartLines[selfplay.StartIndex(g.Number)%len(testStartLines)])
	return g.Prefix() == len(line) && g.Starts == 1 && slices.Equal(uciMoves(g)[:len(line)], line)
}

func uciMoves(g *selfplay.Game) []string {
	moves := make([]string, len(g.Moves))
	for i, m := range g.Moves {
		moves[i] = m.String()
	}
	return moves
}

func TestAStartsRunNeedsAStartForEachAttackingGameShorterThanThePlyCap(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want error
	}{
		{"too few starts", []string{"-starts", writeStarts(t, halfAChunk-1, testStartLines...)}, errFewStarts},
		{
			"a start at the ply cap",
			[]string{"-starts", writeStarts(t, halfAChunk, longStart), "-ply-cap", "10"},
			errLongStart,
		},
		{"no starts file", []string{"-starts", filepath.Join(t.TempDir(), "none.txt")}, os.ErrNotExist},
	}
	for _, tt := range tests {
		if err := runGames(t, append([]string{"-out", t.TempDir()}, tt.args...)...); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}
}
