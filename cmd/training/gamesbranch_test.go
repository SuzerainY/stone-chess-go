package main

import (
	"path/filepath"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

func TestABranchRunNamesItsRatesAndWritesEachBranchAfterItsParent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "games")
	err := runGames(t, "-out", dir, "-attacking-rate", "20000", "-locked-rate", "15000", "-ply-cap", "40")
	if err != nil {
		t.Fatal(err)
	}
	header, err := readHeader(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := [startkinds.NumKinds]int{startkinds.Attacking: 20_000, startkinds.Locked: 15_000}
	if header.Recipe.BranchRates != want {
		t.Errorf("header names the rates %v, want %v", header.Recipe.BranchRates, want)
	}
	games, err := readChunk(dir, &header.Recipe, 0)
	if err != nil {
		t.Fatal(err)
	}
	var parent *selfplay.Game
	var kinds [startkinds.NumKinds]int
	for i := range games {
		g := &games[i]
		kinds[g.Kind]++
		if g.Kind == startkinds.Ordinary {
			parent = g
		} else if g.Number != parent.Number {
			t.Fatalf("a %v branch of game %d follows game %d", g.Kind, g.Number, parent.Number)
		}
	}
	if kinds[startkinds.Ordinary] != selfplay.GamesPerChunk || kinds[startkinds.Attacking] == 0 {
		t.Errorf("games of each kind %v", kinds)
	}
}
