package selfplay

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const foolsMate = "0 1 0-1 checkmate f2f3 e7e5 g2g4:-5 d8h4:31999"

func foolsRecipe() Recipe {
	r := testRecipe()
	r.RandomPlies = 2
	return r
}

func copiesNumbered(games []Game, count int, first uint64) []Game {
	copies := make([]Game, count)
	for i := range copies {
		copies[i] = games[i%len(games)]
		copies[i].Number = first + uint64(i)
	}
	return copies
}

func TestAChunkReadsBackAsTheGamesItWasWrittenFrom(t *testing.T) {
	r := testRecipe()
	const chunk = 3
	games := copiesNumbered(playGames(&r, 0, testGames, 3), GamesPerChunk, chunk*GamesPerChunk)
	got, err := ParseChunk(FormatChunk(games, &r), &r, chunk)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, games) {
		t.Fatal("the chunk read back differs from the games written")
	}
}

func TestAChunkNeedsAllItsGamesInOrder(t *testing.T) {
	r := testRecipe()
	games := copiesNumbered(playGames(&r, 0, 2, 2), GamesPerChunk, 0)
	if _, err := ParseChunk(FormatChunk(games[1:], &r), &r, 0); !errors.Is(err, errCount) {
		t.Errorf("a short chunk: %v, want %v", err, errCount)
	}
	if _, err := ParseChunk(FormatChunk(games, &r), &r, 1); !errors.Is(err, errNumber) {
		t.Errorf("chunk 0's games read as chunk 1: %v, want %v", err, errNumber)
	}
}

func TestAGameLineIsReadOnlyIfItIsExactlyAPlayableRecord(t *testing.T) {
	tests := []struct {
		name, line string
		want       error
	}{
		{"the wrong result", strings.Replace(foolsMate, "0-1", "1-0", 1), errResult},
		{"the wrong ending", strings.Replace(foolsMate, "checkmate", "stalemate", 1), errEnding},
		{"an unknown ending", strings.Replace(foolsMate, "checkmate", "resigned", 1), errUnknownID},
		{"no starts", strings.Replace(foolsMate, "0 1 ", "0 0 ", 1), errStarts},
		{"a random ply with a score", strings.Replace(foolsMate, "f2f3", "f2f3:0", 1), errScore},
		{"a searched move without one", strings.Replace(foolsMate, "g2g4:-5", "g2g4", 1), errScore},
		{"a score beyond mate", strings.Replace(foolsMate, "31999", "32001", 1), errScore},
		{"a score with a plus sign", strings.Replace(foolsMate, ":-5", ":+5", 1), errLine},
		{"a move after mate", foolsMate + " e1f2:0", errAfterEnd},
		{"a game cut short", strings.TrimSuffix(foolsMate, " d8h4:31999"), errEnding},
		{"two spaces", strings.Replace(foolsMate, " ", "  ", 1), errLine},
		{"a trailing space", foolsMate + " ", errLine},
		{"no moves", "0 1 *", errLine},
	}
	r := foolsRecipe()
	if _, err := parseGame(foolsMate, &r); err != nil {
		t.Fatalf("fool's mate: %v", err)
	}
	for _, tt := range tests {
		if _, err := parseGame(tt.line, &r); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestAGameLongerThanThePlyCapIsRefused(t *testing.T) {
	r := foolsRecipe()
	r.PlyCap = 3
	if _, err := parseGame(foolsMate, &r); !errors.Is(err, errLongGame) {
		t.Fatalf("got %v, want %v", err, errLongGame)
	}
}

func FuzzParseGame(f *testing.F) {
	r := foolsRecipe()
	f.Add(foolsMate)
	for _, g := range playGames(&r, 0, 2, 2) {
		f.Add(g.line(r.RandomPlies))
	}
	f.Fuzz(func(t *testing.T, line string) {
		g, err := parseGame(line, &r)
		if err != nil {
			return
		}
		if again, err := parseGame(g.line(r.RandomPlies), &r); err != nil || !reflect.DeepEqual(again, g) {
			t.Fatalf("%q read as a game that does not read back: %v", line, err)
		}
	})
}
