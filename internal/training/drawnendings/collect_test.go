package drawnendings

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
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

func referenceReached(start *board.Position, moves []chess.Move) []string {
	var fens []string
	var signatures []Signature
	taken := map[Signature]bool{}
	p := *start
	for ply, m := range moves {
		s := SignatureOf(&p)
		signatures = append(signatures, s)
		held := ply >= netdata.ImbalancePlies
		for back := 1; held && back <= netdata.ImbalancePlies; back++ {
			held = signatures[ply-back] == s
		}
		passes := Ending(&p) && netdata.PositionVerdict(&p, m) == netdata.Passed
		if ply >= netdata.OpeningPlies && held && passes && !taken[s] {
			taken[s] = true
			fens = append(fens, p.FEN())
		}
		p.Make(m)
	}
	return fens
}

func TestAWalkGivesEachTypeAtItsFirstPlyThatHasHeldItAndPassesTheRules(t *testing.T) {
	start := mustParse(t, sevenMenFEN)
	types := 0
	for seed := range uint64(walks) {
		moves := randomWalk(&start, seed, endingPlies)
		want := referenceReached(&start, moves)
		got := Reached(&start, moves)
		if len(got) != len(want) {
			t.Fatalf("walk %d: %d positions, want %d", seed, len(got), len(want))
		}
		for i := range got {
			if got[i].FEN() != want[i] {
				t.Fatalf("walk %d: position %d is %s, want %s", seed, i, got[i].FEN(), want[i])
			}
		}
		types += len(got)
	}
	if types <= walks {
		t.Fatalf("%d walks gave %d positions, want walks that change type", walks, types)
	}
}

func reachingGame(t *testing.T) selfplay.Game {
	t.Helper()
	start := board.StartPosition()
	for n := range uint64(reachingScan) {
		moves := randomWalk(&start, n, gamePlies)
		if len(Reached(&start, moves)) > 0 {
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
	reached := Reached(&start, g.Moves)
	held := numberWhere(t, s, &g, true)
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
