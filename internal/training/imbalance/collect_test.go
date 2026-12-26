package imbalance

import (
	"fmt"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/notation"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
)

const (
	queenVsTwoRooksFEN    = "1r2k2r/ppp5/8/8/8/8/PPP5/3QK3 w - - 0 1"
	queenVsThreeMinorsFEN = "1nb1kb2/ppp5/8/8/8/8/PPP5/3QK3 w - - 0 1"
	walkSeed              = 0x696d62616c616e63
	walkPlies             = 30
	selfPlayPlies         = 300
	randomPrefix          = 8
	reachingScan          = 2000
	fillGames             = 400
	testSource            = "gauntlet"
)

var testRecipe = selfplay.Recipe{
	Seed: 1, Nodes: 4000, SoftNodes: 1000, RandomPlies: selfplay.PlyRange{Min: randomPrefix, Max: randomPrefix},
}

func quietWalk(t *testing.T, fen string, seed uint64) (board.Position, []chess.Move) {
	t.Helper()
	start, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	source := chess.NumberedSplitMix(walkSeed, seed)
	p := start
	var moves []chess.Move
	for range walkPlies {
		var quiet board.MoveList
		p.GenerateQuiet(&quiet)
		if quiet.Len() == 0 {
			break
		}
		m := quiet.Moves()[source.Below(quiet.Len())]
		moves = append(moves, m)
		p.Make(m)
	}
	return start, moves
}

func pgnOf(start *board.Position, moves []chess.Move) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[SetUp \"1\"]\n[FEN \"%s\"]\n\n", start.FEN())
	p := *start
	for ply, m := range moves {
		if ply%2 == 0 {
			fmt.Fprintf(&b, "%d. ", ply/2+1)
		}
		b.WriteString(notation.SAN(&p, m) + " ")
		p.Make(m)
	}
	b.WriteString("*\n\n")
	return b.String()
}

func positionAt(start *board.Position, moves []chess.Move, ply int) board.Position {
	p := *start
	for _, m := range moves[:ply] {
		p.Make(m)
	}
	return p
}

func TestAPGNGameGivesThePositionWhereItReachesTheImbalance(t *testing.T) {
	start, moves := quietWalk(t, queenVsTwoRooksFEN, 1)
	c := NewCollector()
	limits := c.PGNLimits()
	if err := c.AddPGN(testSource, pgnOf(&start, moves), &limits); err != nil {
		t.Fatal(err)
	}
	ply := netdata.ReachedImbalances(&start, moves)[netdata.QueenVsTwoRooks]
	if ply == netdata.NoPly {
		t.Fatal("the walk never reaches the queen against two rooks")
	}
	want := positionAt(&start, moves, ply)
	got := c.File().Positions
	if len(got) != 1 || got[0] != (Position{Class: netdata.QueenVsTwoRooks, Source: testSource, FEN: want.FEN()}) {
		t.Fatalf("took %+v, want the position at ply %d, %s", got, ply, want.FEN())
	}
}

func TestAShortImbalanceTakesEveryPGNCandidateAndOneAtItsMinimumNone(t *testing.T) {
	c := NewCollector()
	limits := c.PGNLimits()
	for seed := range uint64(fillGames) {
		start, moves := quietWalk(t, queenVsThreeMinorsFEN, seed)
		if err := c.AddPGN(testSource, pgnOf(&start, moves), &limits); err != nil {
			t.Fatal(err)
		}
	}
	taken := c.Counts()[netdata.QueenVsThreeMinors]
	if taken <= Minimums[netdata.QueenVsThreeMinors] {
		t.Fatalf("%d positions from %d games, want every candidate, more than the minimum %d", taken, fillGames,
			Minimums[netdata.QueenVsThreeMinors])
	}
	if got := c.PGNLimits()[netdata.QueenVsThreeMinors]; got != 0 {
		t.Fatalf("an imbalance past its minimum may take %d more from PGN games, want 0", got)
	}
	if got := c.PGNLimits()[netdata.QueenVsTwoRooks]; got != noLimit {
		t.Fatalf("an empty imbalance may take %d from PGN games, want every candidate", got)
	}
}

func TestAPositionIsTakenOnceAndAnImbalanceNoMoreThanItsLimit(t *testing.T) {
	c := NewCollector()
	start, moves := quietWalk(t, queenVsTwoRooksFEN, 2)
	const limit = 2
	for ply := range limit + 1 {
		p := positionAt(&start, moves, ply)
		c.add(netdata.QueenVsTwoRooks, testSource, &p, limit)
		c.add(netdata.QueenVsTwoRooks, testSource, &p, limit)
	}
	if got := c.Counts()[netdata.QueenVsTwoRooks]; got != limit {
		t.Fatalf("%d positions, want %d", got, limit)
	}
}

func TestAPGNSourceMustBeOneWord(t *testing.T) {
	for _, source := range []string{"", "two words", "tab\there"} {
		limits := NewCollector().PGNLimits()
		if err := NewCollector().AddPGN(source, "", &limits); err == nil {
			t.Errorf("source %q was accepted", source)
		}
	}
}

func walkGame(number uint64) selfplay.Game {
	source := chess.NumberedSplitMix(walkSeed, number)
	p := board.StartPosition()
	g := selfplay.Game{Number: number, Starts: 1, Ending: selfplay.Checkmate}
	for len(g.Moves) < selfPlayPlies {
		var legal board.MoveList
		p.GenerateLegal(&legal)
		if legal.Len() == 0 {
			break
		}
		m := legal.Moves()[source.Below(legal.Len())]
		g.Moves = append(g.Moves, m)
		p.Make(m)
	}
	g.Labels = make([]selfplay.Label, max(len(g.Moves)-randomPrefix, 0))
	return g
}

func reachingGame(t *testing.T, s *netdata.Selector) selfplay.Game {
	t.Helper()
	for n := range uint64(reachingScan) {
		g := walkGame(n)
		for _, ply := range s.Imbalances(&g) {
			if ply != netdata.NoPly {
				return g
			}
		}
	}
	t.Fatalf("no walk of %d reaches an imbalance", reachingScan)
	return selfplay.Game{}
}

func numberWhere(t *testing.T, s *netdata.Selector, game *selfplay.Game, heldOut bool) selfplay.Game {
	t.Helper()
	g := *game
	for n := range uint64(reachingScan) {
		g.Number = n
		if s.HeldOut(&g) == heldOut {
			return g
		}
	}
	t.Fatalf("no number below %d gives held out %v", reachingScan, heldOut)
	return g
}

func TestSelfPlayGivesOnlyHeldOutGamesTheirReachedPositions(t *testing.T) {
	s, err := netdata.NewSelector(&testRecipe)
	if err != nil {
		t.Fatal(err)
	}
	g := reachingGame(t, s)
	reached := s.Imbalances(&g)
	held := numberWhere(t, s, &g, true)
	begin := board.StartPosition()
	c := NewCollector()
	c.AddSelfPlay(s, &held)
	for _, p := range c.File().Positions {
		at := positionAt(&begin, g.Moves, reached[p.Class])
		if p.Source != SelfPlaySource || p.FEN != at.FEN() {
			t.Fatalf("took %+v, want %s from %s", p, at.FEN(), SelfPlaySource)
		}
	}
	if len(c.File().Positions) == 0 {
		t.Fatal("a held-out game that reaches an imbalance gave nothing")
	}
	trained := numberWhere(t, s, &g, false)
	c = NewCollector()
	c.AddSelfPlay(s, &trained)
	if got := c.File().Positions; len(got) != 0 {
		t.Fatalf("a training game gave %+v", got)
	}
}
