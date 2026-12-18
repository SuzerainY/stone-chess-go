package selfplay

import (
	"reflect"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const testGames = 6

func testRecipe() Recipe {
	return Recipe{Seed: 1, Nodes: 200, StartNodes: 200, StartMaxScore: 300, RandomPlies: 8, PlyCap: 60, HashMB: 1}
}

func positionAfter(g *Game, plies int) board.Position {
	p := board.StartPosition()
	for _, m := range g.Moves[:plies] {
		p.Make(m)
	}
	return p
}

func TestGamesDependOnlyOnTheRecipeAndTheirNumber(t *testing.T) {
	r := testRecipe()
	alone, shared := playGames(&r, 0, testGames, 1), playGames(&r, 0, testGames, 3)
	if !reflect.DeepEqual(alone, shared) {
		t.Fatal("one worker and three workers played different games")
	}
	if late := newPlayer(r.HashMB).play(&r, testGames-1); !reflect.DeepEqual(late, alone[testGames-1]) {
		t.Fatal("a fresh player played the last game differently from a player that played the others first")
	}
	other := r
	other.Seed++
	if reflect.DeepEqual(playGames(&other, 0, testGames, 3), alone) {
		t.Fatal("another seed played the same games")
	}
}

func TestEveryStartIsLiveAndBalancedWithinTheRecipe(t *testing.T) {
	r := testRecipe()
	r.StartMaxScore = 30
	redrawn := 0
	pl := newPlayer(r.HashMB)
	for _, g := range playGames(&r, 0, testGames, 3) {
		p := positionAfter(&g, r.RandomPlies)
		if _, over := endingOf(&p); over {
			t.Fatalf("game %d starts from a finished position", g.Number)
		}
		if !pl.balanced(&p, &r) {
			t.Fatalf("game %d starts beyond ±%d", g.Number, r.StartMaxScore)
		}
		redrawn += g.Starts - 1
	}
	if redrawn == 0 {
		t.Fatal("no start was drawn again with a bound of 30 centipawns")
	}
}

func TestGamesEndByTheRulesOrAtThePlyCapWithAScorePerSearchedMove(t *testing.T) {
	r := testRecipe()
	for _, g := range playGames(&r, 0, testGames, 3) {
		p := positionAfter(&g, len(g.Moves))
		ending, over := endingOf(&p)
		if over && ending != g.Ending || !over && (g.Ending != PlyCap || len(g.Moves) != r.PlyCap) {
			t.Errorf("game %d ends %v after %d plies, the position says %v, over %v",
				g.Number, g.Ending, len(g.Moves), ending, over)
		}
		if len(g.Scores) != len(g.Moves)-r.RandomPlies {
			t.Errorf("game %d has %d scores for %d searched moves", g.Number, len(g.Scores), len(g.Moves)-r.RandomPlies)
		}
	}
}

func TestAPlayedMoveIsTheSearchsBestWithItsScore(t *testing.T) {
	r := testRecipe()
	g := newPlayer(r.HashMB).play(&r, 0)
	s := newPlayer(r.HashMB).searcher
	p := positionAfter(&g, r.RandomPlies)
	s.NewGame()
	got := s.Search(&p, &search.Limits{Depth: search.MaxPly, Nodes: r.Nodes})
	if got.Best != g.Moves[r.RandomPlies] || got.Score != g.Scores[0] {
		t.Fatalf("first searched move %v %d, a fresh search gives %v %d",
			g.Moves[r.RandomPlies], g.Scores[0], got.Best, got.Score)
	}
}
