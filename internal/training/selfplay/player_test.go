package selfplay

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

const testGames = 6

func testRecipe() Recipe {
	return Recipe{
		Seed: 1, Nodes: 200, StartNodes: 200, StartMaxScore: 300,
		RandomPlies: PlyRange{Min: 8, Max: 8}, PlyCap: 60, HashMB: 1,
	}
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
	alone, shared := playGames(&r, nil, 0, testGames, 1), playGames(&r, nil, 0, testGames, 3)
	if !reflect.DeepEqual(alone, shared) {
		t.Fatal("one worker and three workers played different games")
	}
	if late := newPlayer(r.HashMB).play(&r, nil, testGames-1); !reflect.DeepEqual(late, alone[testGames-1]) {
		t.Fatal("a fresh player played the last game differently from a player that played the others first")
	}
	other := r
	other.Seed++
	if reflect.DeepEqual(playGames(&other, nil, 0, testGames, 3), alone) {
		t.Fatal("another seed played the same games")
	}
}

func TestEveryStartIsLiveAndBalancedWithinTheRecipe(t *testing.T) {
	r := testRecipe()
	r.StartMaxScore = 30
	redrawn := 0
	pl := newPlayer(r.HashMB)
	for _, g := range playGames(&r, nil, 0, testGames, 3) {
		p := positionAfter(&g, r.RandomPlies.Min)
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
	for _, g := range playGames(&r, nil, 0, testGames, 3) {
		p := positionAfter(&g, len(g.Moves))
		ending, over := endingOf(&p)
		if over && ending != g.Ending || !over && (g.Ending != PlyCap || len(g.Moves) != r.PlyCap) {
			t.Errorf("game %d ends %v after %d plies, the position says %v, over %v",
				g.Number, g.Ending, len(g.Moves), ending, over)
		}
		if searched := len(g.Moves) - r.RandomPlies.Min; len(g.Labels) != searched {
			t.Errorf("game %d has %d labels for %d searched moves", g.Number, len(g.Labels), searched)
		}
	}
}

func TestEveryPlayedMoveIsTheBestOfAFreshSearchWithItsScore(t *testing.T) {
	r := testRecipe()
	r.Nodes, r.SoftNodes = 4000, 500
	g := newPlayer(r.HashMB).play(&r, nil, 0)
	limits := search.Limits{Depth: search.MaxPly, Nodes: r.Nodes, SoftNodes: r.SoftNodes}
	for i, label := range g.Labels {
		ply := g.Prefix() + i
		p := positionAfter(&g, ply)
		fresh := newPlayer(r.HashMB)
		fresh.past = keysBefore(g.Moves[:ply])
		got := fresh.searcher.Search(&p, &limits)
		repeats := fresh.lineRepeatsThePast(&p)
		want := Label{Score: got.Score, Depth: got.Depth, Cut: got.Interrupted, Repetition: repeats}
		if got.Best != g.Moves[ply] || label != want {
			t.Fatalf("ply %d: played %v labelled %+v, a fresh searcher gives %v labelled %+v", ply, g.Moves[ply],
				label, got.Best, want)
		}
	}
}

func TestALineIsFlaggedOnlyWhenItEndsInADrawOnAPositionFromBeforeItsRoot(t *testing.T) {
	const shuffled, opened = "g1f3 g8f6 f3g1 f6g8 g1f3 g8f6", "e2e4 e7e5"
	tests := []struct {
		name, game, line string
		want             bool
	}{
		{"the standard position a third time", shuffled, "f3g1 f6g8", true},
		{"a position seen once before", shuffled, "f3g1", false},
		{"passing a third time and ending elsewhere", shuffled, "f3g1 f6g8 b1c3", false},
		{"a repetition inside the line only", opened, "g1f3 g8f6 f3g1 f6g8 g1f3", false},
	}
	for _, tt := range tests {
		game := testMoves(t, tt.game)
		pl := newPlayer(1)
		pl.past = keysBefore(game)
		root := board.StartPosition()
		for _, m := range game {
			root.Make(m)
		}
		pl.line = movesFrom(t, &root, tt.line)
		if got := pl.lineRepeatsThePast(&root); got != tt.want {
			t.Errorf("%s: flagged %v, want %v", tt.name, got, tt.want)
		}
	}
}

const repetitionScanGames = 32

func TestEveryLabelWhoseLineRepeatsThePastIsADraw(t *testing.T) {
	r := testRecipe()
	r.Nodes, r.SoftNodes, r.PlyCap = 2000, 300, 200
	flaggedInRepetitions := 0
	for _, g := range playGames(&r, nil, 0, repetitionScanGames, 3) {
		for i, label := range g.Labels {
			if !label.Repetition {
				continue
			}
			flaggedInRepetitions += indicator(g.Ending == Repetition)
			if label.Score != search.Draw {
				t.Errorf("game %d, label %d: flagged for repetition with score %d", g.Number, i, label.Score)
			}
		}
	}
	if flaggedInRepetitions == 0 {
		t.Fatalf("no game of the first %d drawn by repetition has a flagged label, so the test checks nothing",
			repetitionScanGames)
	}
}

func TestAnAttackingGameIsSearchedFromItsStartAndAnOrdinaryOneFromRandomPlies(t *testing.T) {
	r := startsRecipe(2)
	starts := []Start{testMoves(t, "e2e4 e7e5 g1f3"), testMoves(t, "d2d4 d7d5")}
	pl := newPlayer(r.HashMB)
	for _, tt := range []struct {
		number uint64
		start  []chess.Move
	}{{HalfBlock, starts[0]}, {HalfBlock + 1, starts[1]}, {2 * HalfBlock, nil}} {
		g := pl.play(&r, starts, tt.number)
		if tt.start == nil {
			if g.Prefix() != r.RandomPlies.Min {
				t.Errorf("game %d: %d unsearched plies, want %d", tt.number, g.Prefix(), r.RandomPlies.Min)
			}
			continue
		}
		if g.Starts != 1 || g.Prefix() != len(tt.start) || !slices.Equal(g.Moves[:len(tt.start)], tt.start) {
			t.Errorf("game %d: %d starts, moves %v, want %v then searches", tt.number, g.Starts, g.Moves, tt.start)
		}
	}
}

func testMoves(t *testing.T, line string) []chess.Move {
	t.Helper()
	p := board.StartPosition()
	return movesFrom(t, &p, line)
}

func movesFrom(t *testing.T, from *board.Position, line string) []chess.Move {
	t.Helper()
	p := *from
	var moves []chess.Move
	for text := range strings.FieldsSeq(line) {
		m, err := notation.ParseUCI(&p, text)
		if err != nil {
			t.Fatal(err)
		}
		moves = append(moves, m)
		p.Make(m)
	}
	return moves
}

func TestRandomPliesThatPassThroughARepetitionAreDrawnAgain(t *testing.T) {
	lead := testMoves(t, "a2a3 d7d5 b2b3 e7e5 g2g4 g8f6 g4g5 f6g4 h2h3 g4f2 e1f2 f8c5 e2e3 e5e4 "+
		"d2d4 d8g5 b1c3 g5h4 f2g2 h4g5 g2f2 g5h4 f2g2 h4g5")
	p := board.StartPosition()
	for _, m := range lead {
		p.Make(m)
	}
	repeat := movesFrom(t, &p, "g2f2")[0]
	legal := sortedLegal(&p)
	for n := range uint64(1000) {
		source := chess.NumberedSplitMix(1, n)
		draw := source
		if legal[draw.Below(len(legal))] != repeat {
			continue
		}
		if moves, _, ok := randomPlies(lead, BranchPlies, &source); ok {
			t.Fatalf("random plies %v after a threefold repetition accepted", moves[len(lead):])
		}
		return
	}
	t.Fatal("no source draws the repeating move")
}
