package selfplay

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/notation"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

func TestPGNReadsBackAsTheSameGamesWithTheirResults(t *testing.T) {
	r := testRecipe()
	games := playGames(&r, nil, 0, testGames, 3)
	parsed, err := notation.ParseGames(PGN(games))
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != len(games) {
		t.Fatalf("%d games read back, want %d", len(parsed), len(games))
	}
	for i, pg := range parsed {
		g := &games[i]
		if pg.Result != g.Result().String() || pg.Tags["Ending"] != g.Ending.String() || len(pg.Plies) != len(g.Moves) {
			t.Fatalf("game %d read back as %s %s with %d plies", g.Number, pg.Result, pg.Tags["Ending"], len(pg.Plies))
		}
		for j, ply := range pg.Plies {
			if ply.Move != g.Moves[j] || (len(ply.Comments) == 1) != (j >= r.RandomPlies) {
				t.Fatalf("game %d, ply %d: %s with comments %q", g.Number, j+1, ply.SAN, ply.Comments)
			}
		}
	}
}

func TestScoresReadInPawnsOrAsMovesToMate(t *testing.T) {
	tests := []struct {
		white int
		want  string
	}{
		{0, "+0.00"},
		{31, "+0.31"},
		{-150, "-1.50"},
		{search.Mate - 1, "#1"},
		{search.Mate - 3, "#2"},
		{-(search.Mate - 2), "#-1"},
		{-(search.Mate - 4), "#-2"},
	}
	for _, tt := range tests {
		if got := scoreText(tt.white); got != tt.want {
			t.Errorf("scoreText(%d) = %q, want %q", tt.white, got, tt.want)
		}
	}
}
