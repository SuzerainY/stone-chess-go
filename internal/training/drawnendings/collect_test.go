package drawnendings

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	walkSeed     = 0x6472617773
	endingPlies  = 160
	gamePlies    = 1200
	walks        = 40
	reachingScan = 400
	numberScan   = 4000
	randomPrefix = 8
)

var testRecipe = selfplay.Recipe{
	Seed: 1, Nodes: 4000, SoftNodes: 1000, RandomPlies: selfplay.PlyRange{Min: randomPrefix, Max: randomPrefix},
}

func randomWalk(start *board.Position, seed uint64, plies int) []chess.Move {
	source := chess.NumberedSplitMix(walkSeed, seed)
	p := *start
	var moves []chess.Move
	for len(moves) < plies {
		var legal board.MoveList
		p.GenerateLegal(&legal)
		if legal.Len() == 0 {
			break
		}
		m := legal.Moves()[source.Below(legal.Len())]
		moves = append(moves, m)
		p.Make(m)
	}
	return moves
}

func referenceQualifying(start *board.Position, moves []chess.Move) []typePlies {
	var types []typePlies
	var signatures []Signature
	p := *start
	for ply, m := range moves {
		s := SignatureOf(&p)
		signatures = append(signatures, s)
		held := ply >= netdata.ImbalancePlies
		for back := 1; held && back <= netdata.ImbalancePlies; back++ {
			held = signatures[ply-back] == s
		}
		passes := Ending(&p) && netdata.PositionVerdict(&p, m) == netdata.Passed
		if ply >= netdata.OpeningPlies && held && passes {
			if len(types) == 0 || types[len(types)-1].signature != s {
				types = append(types, typePlies{signature: s})
			}
			types[len(types)-1].plies = append(types[len(types)-1].plies, ply)
		}
		p.Make(m)
	}
	return types
}

func samePlies(a, b []typePlies) bool {
	return slices.EqualFunc(a, b, func(x, y typePlies) bool {
		return x.signature == y.signature && slices.Equal(x.plies, y.plies)
	})
}

func TestEveryPlyThatHasHeldItsTypeAndPassesTheRulesQualifies(t *testing.T) {
	start := mustParse(t, sevenMenFEN)
	types := 0
	for seed := range uint64(walks) {
		moves := randomWalk(&start, seed, endingPlies)
		want := referenceQualifying(&start, moves)
		if got := qualifyingPlies(&start, moves); !samePlies(got, want) {
			t.Fatalf("walk %d: %+v, want %+v", seed, got, want)
		}
		types += len(want)
	}
	if types <= walks {
		t.Fatalf("%d walks gave %d types, want walks that change type", walks, types)
	}
}

func TestEachTypeGivesOnePlyDrawnFromTheGamesNumber(t *testing.T) {
	types := []typePlies{{plies: []int{20, 21, 22}}, {plies: []int{40, 41}}}
	const game = 77
	source := chess.NumberedSplitMix(plySalt, game)
	want := []int{types[0].plies[source.Below(3)], types[1].plies[source.Below(2)]}
	if got := chosenPlies(types, game); !slices.Equal(got, want) {
		t.Fatalf("chose %v, want %v", got, want)
	}
}

func TestTheChosenPlyIsSpreadEvenlyOverTheQualifyingPlies(t *testing.T) {
	const plies, games = 4, 4000
	types := []typePlies{{plies: []int{30, 31, 32, 33}}}
	var counts [plies]int
	for game := range uint64(games) {
		counts[chosenPlies(types, game)[0]-30]++
	}
	for ply, n := range counts {
		if n < games/plies*9/10 || n > games/plies*11/10 {
			t.Errorf("ply %d chosen %d times of %d, want about %d", ply, n, games, games/plies)
		}
	}
}

func TestAWalkGivesThePositionsAtItsChosenPlies(t *testing.T) {
	start := mustParse(t, sevenMenFEN)
	later := 0
	for seed := range uint64(walks) {
		moves := randomWalk(&start, seed, endingPlies)
		types := qualifyingPlies(&start, moves)
		chosen := chosenPlies(types, seed)
		got := Reached(&start, moves, seed)
		if len(got) != len(chosen) {
			t.Fatalf("walk %d: %d positions for %d types", seed, len(got), len(chosen))
		}
		for i, ply := range chosen {
			want := start
			for _, m := range moves[:ply] {
				want.Make(m)
			}
			if got[i].FEN() != want.FEN() {
				t.Fatalf("walk %d: position %d is %s, want ply %d, %s", seed, i, got[i].FEN(), ply, want.FEN())
			}
		}
		for i := range types {
			later += indicator(!slices.Contains(chosen, types[i].plies[0]))
		}
	}
	if later == 0 {
		t.Fatal("every type gave its first qualifying ply")
	}
}

func reachingGame(t *testing.T) selfplay.Game {
	t.Helper()
	start := board.StartPosition()
	for n := range uint64(reachingScan) {
		moves := randomWalk(&start, n, gamePlies)
		if len(Reached(&start, moves, n)) > 0 {
			g := selfplay.Game{Number: n, Starts: 1, Ending: selfplay.Checkmate, Moves: moves}
			g.Labels = make([]selfplay.Label, max(len(g.Moves)-randomPrefix, 0))
			return g
		}
	}
	t.Fatalf("no walk of %d reaches an ending", reachingScan)
	return selfplay.Game{}
}

func numberWhere(t *testing.T, s *netdata.Selector, game *selfplay.Game, heldOut bool) selfplay.Game {
	t.Helper()
	g := *game
	for n := range uint64(numberScan) {
		g.Number = n
		if s.HeldOut(&g) == heldOut {
			return g
		}
	}
	t.Fatalf("no number below %d gives held out %v", numberScan, heldOut)
	return g
}

func TestOnlyHeldOutGamesGiveTheirEndings(t *testing.T) {
	s, err := netdata.NewSelector(&testRecipe)
	if err != nil {
		t.Fatal(err)
	}
	g := reachingGame(t)
	start := board.StartPosition()
	held := numberWhere(t, s, &g, true)
	reached := Reached(&start, g.Moves, held.Number)
	c := NewCollector()
	c.AddSelfPlay(s, &held)
	got := c.File().Positions
	if len(got) != len(reached) {
		t.Fatalf("a held-out game gave %d positions, want %d", len(got), len(reached))
	}
	for i, p := range got {
		if p.FEN != reached[i].FEN() || p.Game != held.Number || p.Signature != SignatureOf(&reached[i]) {
			t.Fatalf("took %+v, want %s from game %d", p, reached[i].FEN(), held.Number)
		}
	}
	trained := numberWhere(t, s, &g, false)
	c = NewCollector()
	c.AddSelfPlay(s, &trained)
	if got := c.File().Positions; len(got) != 0 {
		t.Fatalf("a training game gave %+v", got)
	}
}

func TestAPositionOrItsColourFlipIsTakenOnce(t *testing.T) {
	p := mustParse(t, rookPawnFEN)
	flipped := mustParse(t, "4k2R/1r6/8/3p4/8/4K3/8/8 b - - 0 1")
	c := NewCollector()
	c.add(1, &p)
	c.add(2, &p)
	c.add(3, &flipped)
	if got := len(c.File().Positions); got != 1 {
		t.Fatalf("took %d, want 1", got)
	}
}

func TestATypeTakesAtMostItsCandidates(t *testing.T) {
	first, second := mustParse(t, rookPawnFEN), mustParse(t, "8/8/4k3/8/3P4/8/2R5/4K2r w - - 0 1")
	c := NewCollector()
	c.perType[SignatureOf(&first)] = CandidatesPerType - 1
	c.add(1, &first)
	c.add(2, &second)
	if got := c.File().Positions; len(got) != 1 || got[0].FEN != rookPawnFEN {
		t.Fatalf("took %+v, want only the first", got)
	}
}
