package selfplay

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

const foolsMate = "0 1 0-1 checkmate f2f3 e7e5 g2g4:-5 d8h4:31999"

func foolsRecipe() Recipe {
	r := testRecipe()
	r.RandomPlies = PlyRange{Min: 2, Max: 2}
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
	games := copiesNumbered(playGames(&r, nil, 0, testGames, 3), GamesPerChunk, chunk*GamesPerChunk)
	got, err := ParseChunk(FormatChunk(games), &r, chunk)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, games) {
		t.Fatal("the chunk read back differs from the games written")
	}
}

func TestAChunkNeedsAllItsGamesInOrder(t *testing.T) {
	r := testRecipe()
	games := copiesNumbered(playGames(&r, nil, 0, 2, 2), GamesPerChunk, 0)
	if _, err := ParseChunk(FormatChunk(games[:len(games)-1]), &r, 0); !errors.Is(err, errCount) {
		t.Errorf("a short chunk: %v, want %v", err, errCount)
	}
	if _, err := ParseChunk(FormatChunk(games), &r, 1); !errors.Is(err, errNumber) {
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

const labelledFoolsMate = "0 1 0-1 checkmate f2f3 e7e5 g2g4:-5:3cr d8h4:31999:1"

func labelledFoolsRecipe() Recipe {
	r := foolsRecipe()
	r.SoftNodes = r.Nodes
	return r
}

func TestALabelledRunsChunkReadsBackWithEachDepthAndCut(t *testing.T) {
	r := testRecipe()
	r.Nodes, r.SoftNodes = 4000, 500
	games := copiesNumbered(playGames(&r, nil, 0, 2, 2), GamesPerChunk, 0)
	got, err := ParseChunk(FormatChunk(games), &r, 0)
	if err != nil || !reflect.DeepEqual(got, games) {
		t.Fatalf("the chunk read back differs from the games written: %v", err)
	}
	if label := got[0].Labels[0]; label.Depth < 1 {
		t.Fatalf("a labelled run's first label %+v has no depth", label)
	}
}

func TestALabelledGameReadsItsDepthsCutsAndRepetitions(t *testing.T) {
	r := labelledFoolsRecipe()
	g, err := parseGame(labelledFoolsMate, &r)
	want := []Label{{Score: -5, Depth: 3, Cut: true, Repetition: true}, {Score: 31999, Depth: 1}}
	if err != nil || !reflect.DeepEqual(g.Labels, want) {
		t.Fatalf("parseGame = %+v, %v, want labels %+v", g.Labels, err, want)
	}
}

func TestALabelIsReadOnlyInTheFormItsRunWritesIt(t *testing.T) {
	labelled, plain := labelledFoolsRecipe(), foolsRecipe()
	tests := []struct {
		name, line string
		recipe     *Recipe
		want       error
	}{
		{"a depth in a run without labels", strings.Replace(foolsMate, ":-5", ":-5:3", 1), &plain, errScore},
		{"no depth in a labelled run", strings.Replace(labelledFoolsMate, ":-5:3cr", ":-5", 1), &labelled, errScore},
		{"a depth of 0", strings.Replace(labelledFoolsMate, ":3cr", ":0c", 1), &labelled, errDepth},
		{"a depth beyond the ply limit", strings.Replace(labelledFoolsMate, ":3cr", ":129", 1), &labelled, errDepth},
		{"an unknown mark", strings.Replace(labelledFoolsMate, ":3cr", ":3x", 1), &labelled, errDepth},
		{"a doubled mark", strings.Replace(labelledFoolsMate, ":3cr", ":3cc", 1), &labelled, errDepth},
		{"the marks out of order", strings.Replace(labelledFoolsMate, ":3cr", ":3rc", 1), &labelled, errDepth},
		{"a leading zero", strings.Replace(labelledFoolsMate, ":3cr", ":03c", 1), &labelled, errLine},
		{"a random ply with a label", strings.Replace(labelledFoolsMate, "f2f3", "f2f3:0:1", 1), &labelled, errScore},
	}
	for _, tt := range tests {
		if _, err := parseGame(tt.line, tt.recipe); !errors.Is(err, tt.want) {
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
	plain, labelled := foolsRecipe(), labelledFoolsRecipe()
	f.Add(foolsMate)
	f.Add(labelledFoolsMate)
	for _, r := range []*Recipe{&plain, &labelled} {
		for _, g := range playGames(r, nil, 0, 2, 2) {
			f.Add(g.line())
		}
	}
	f.Fuzz(func(t *testing.T, line string) {
		for _, r := range []*Recipe{&plain, &labelled} {
			g, err := parseGame(line, r)
			if err != nil {
				continue
			}
			if again, err := parseGame(g.line(), r); err != nil || !reflect.DeepEqual(again, g) {
				t.Fatalf("%q read as a game that does not read back: %v", line, err)
			}
		}
	})
}

func TestAnAttackingGameReadsBackWithItsStartUnscored(t *testing.T) {
	r := startsRecipe(HalfBlock)
	starts := make([]Start, HalfBlock)
	for i := range starts {
		starts[i] = testMoves(t, "e2e4 e7e5 g1f3 b8c6 f1c4")
	}
	for _, g := range playGames(&r, starts, HalfBlock, 2, 2) {
		got, err := parseGame(g.line(), &r)
		if err != nil || !reflect.DeepEqual(got, g) {
			t.Errorf("game %d read back as %+v, %v", g.Number, got, err)
		}
		plain := testRecipe()
		if _, err := parseGame(g.line(), &plain); !errors.Is(err, errScore) {
			t.Errorf("game %d read in a run with no starts: %v, want %v", g.Number, err, errScore)
		}
	}
}

func TestAnAttackingGameHasOneStart(t *testing.T) {
	r := startsRecipe(HalfBlock)
	line := "10 2 0-1 checkmate f2f3 e7e5 g2g4:-5 d8h4:31999"
	if _, err := parseGame(line, &r); !errors.Is(err, errStarts) {
		t.Errorf("%q: %v, want %v", line, err, errStarts)
	}
	if _, err := parseGame(strings.Replace(line, " 2 ", " 1 ", 1), &r); err != nil {
		t.Errorf("the same game with one start: %v", err)
	}
}

func TestAGameIDIsHowItsRecordLineNamesIt(t *testing.T) {
	tests := []struct {
		game Game
		want string
	}{
		{Game{Number: 42, Kind: startkinds.Ordinary}, "42"},
		{Game{Number: 42, Kind: startkinds.Attacking, Fork: 18}, "42a 18"},
		{Game{Number: 7, Kind: startkinds.Locked, Fork: 22}, "7l 22"},
	}
	for _, tt := range tests {
		if got := tt.game.ID(); got != tt.want || !strings.HasPrefix(tt.game.head(), tt.want+" ") {
			t.Errorf("%+v: ID %q, line head %q, want %q at its start", tt.game, got, tt.game.head(), tt.want)
		}
	}
}
