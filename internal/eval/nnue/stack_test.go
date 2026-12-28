package nnue

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	searchMaxPly        = 128
	walkDepth           = 2
	playoutSeed         = 0x737461636b
	playoutsPerPosition = 3
	playoutPlies        = 40
	nullMoveOneIn       = 4
	fuzzPlies           = 12
)

var stackFENs = []string{
	"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
	kiwipete,
	"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1",
	"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
	"r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
	"r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
	"r3k2r/8/8/8/8/8/8/R3K2R w - - 0 1",
	"rnbqkbnr/ppp1p1pp/8/3pPp2/8/8/PPPP1PPP/RNBQKBNR w KQkq f6 0 3",
	"8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1",
	"rnbqkbnr/pppp1ppp/8/4p3/4P3/8/PPPP1PPP/RNBQKBNR w KQkq e6 0 2",
	"1r2k3/P7/8/8/8/8/8/4K3 w - - 0 1",
	"4k3/8/8/8/8/8/p7/1R2K3 b - - 0 1",
	"4k3/8/8/3q4/3Q4/8/8/4K3 w - - 0 1",
	"4k3/8/8/8/r6R/8/8/4K3 w - - 0 1",
	"4k3/8/8/3n4/8/4N3/8/4K3 w - - 0 1",
	"4k3/8/8/8/8/8/4q3/4K3 w - - 0 1",
	"4k3/4n3/8/8/8/8/8/4R1K1 w - - 0 1",
}

func legal(p *board.Position) []chess.Move {
	var list board.MoveList
	p.GenerateLegal(&list)
	return slices.Clone(list.Moves())
}

func checkTop(t *testing.T, s *Stack, p *board.Position, after string) {
	t.Helper()
	var want Accumulator
	s.net.Refresh(&want, p)
	for perspective := range chess.Color(chess.NumColors) {
		if s.rows[s.top][perspective] != want[perspective] {
			t.Fatalf("after %s, at %q: %v's accumulator differs from a refresh", after, p.FEN(), perspective)
		}
	}
}

func checkEveryMove(t *testing.T, s *Stack, p *board.Position) {
	t.Helper()
	before := *p
	for _, m := range legal(p) {
		u := s.Make(p, m)
		checkTop(t, s, p, m.String())
		s.Unmake(p, m, u)
		if *p != before {
			t.Fatalf("%v from %q: unmake gives %q", m, before.FEN(), p.FEN())
		}
		checkTop(t, s, p, "unmaking "+m.String())
	}
}

func walk(t *testing.T, s *Stack, p *board.Position, depth int) {
	t.Helper()
	if depth == 0 {
		return
	}
	for _, m := range legal(p) {
		u := s.Make(p, m)
		checkTop(t, s, p, m.String())
		walk(t, s, p, depth-1)
		s.Unmake(p, m, u)
		checkTop(t, s, p, "unmaking "+m.String())
	}
}

func checkNullThenMove(t *testing.T, s *Stack, p *board.Position) {
	t.Helper()
	u := s.MakeNull(p)
	checkTop(t, s, p, "a null move")
	checkEveryMove(t, s, p)
	s.UnmakeNull(p, u)
	checkTop(t, s, p, "unmaking a null move")
}

type madeMove struct {
	move chess.Move
	undo board.Undo
}

func playout(t *testing.T, s *Stack, p *board.Position, rng *chess.SplitMix, plies int) {
	t.Helper()
	root := *p
	var made []madeMove
	for range plies {
		moves := legal(p)
		if len(moves) == 0 {
			break
		}
		checkEveryMove(t, s, p)
		if !p.InCheck() && rng.Next()%nullMoveOneIn == 0 {
			checkNullThenMove(t, s, p)
		}
		m := moves[rng.Next()%uint64(len(moves))]
		made = append(made, madeMove{m, s.Make(p, m)})
	}
	for _, mm := range slices.Backward(made) {
		s.Unmake(p, mm.move, mm.undo)
	}
	if *p != root || s.top != 0 {
		t.Fatalf("unmaking a %d-ply playout from %q gives %q at stack height %d", len(made), root.FEN(), p.FEN(), s.top)
	}
	checkTop(t, s, p, "unmaking the playout")
}

func TestTheStackEqualsARefreshThroughEveryMoveOfTheWalk(t *testing.T) {
	s := NewStack(toyNet(t), walkDepth)
	for _, fen := range stackFENs {
		p := parsed(t, fen)
		s.Reset(&p)
		walk(t, s, &p, walkDepth)
	}
}

func TestTheStackEqualsARefreshThroughRandomPlayoutsAndNullMoves(t *testing.T) {
	s := NewStack(toyNet(t), 2*playoutPlies)
	rng := chess.SplitMix(playoutSeed)
	for _, fen := range stackFENs {
		for range playoutsPerPosition {
			p := parsed(t, fen)
			s.Reset(&p)
			playout(t, s, &p, &rng, playoutPlies)
		}
	}
}

func TestTheStackBuiltAtTheRootAfterAMoveListFollowsTheSearch(t *testing.T) {
	cases := []struct {
		fen   string
		moves []string
	}{
		{
			"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			[]string{
				"e2e4", "e7e5", "g1f3", "b8c6", "f1b5", "a7a6", "b5a4", "g8f6", "e1g1", "f8e7", "f1e1",
				"b7b5", "a4b3", "d7d6", "c2c3", "e8g8", "h2h3", "c6a5", "b3c2", "c7c5", "d2d4", "d8c7",
			},
		},
		{"rnbqkbnr/pppp1ppp/8/4p3/4P3/8/PPPP1PPP/RNBQKBNR w KQkq e6 0 2", []string{"g1f3", "b8c6"}},
		{"r3k2r/8/8/8/8/8/8/R3K2R w - - 0 1", []string{"e1d1", "e8f8"}},
	}
	s := NewStack(toyNet(t), walkDepth)
	for _, c := range cases {
		p := parsed(t, c.fen)
		for _, uci := range c.moves {
			p.Make(moveNamed(t, &p, uci))
		}
		s.Reset(&p)
		checkTop(t, s, &p, "the move list")
		walk(t, s, &p, walkDepth)
	}
}

func moveNamed(t *testing.T, p *board.Position, uci string) chess.Move {
	t.Helper()
	for _, m := range legal(p) {
		if m.String() == uci {
			return m
		}
	}
	t.Fatalf("%s is not legal in %q", uci, p.FEN())
	return 0
}

func TestTheStackFollowsAGameToTheSearchsDeepestPly(t *testing.T) {
	s := NewStack(toyNet(t), searchMaxPly)
	if len(s.rows) != searchMaxPly+1 {
		t.Fatalf("a stack for %d plies holds %d accumulators", searchMaxPly, len(s.rows))
	}
	p := parsed(t, kiwipete)
	s.Reset(&p)
	rng := chess.SplitMix(playoutSeed)
	for s.top < searchMaxPly {
		moves := legal(&p)
		if len(moves) == 0 {
			t.Fatalf("the game ended at ply %d", s.top)
		}
		if !p.InCheck() && rng.Next()%nullMoveOneIn == 0 {
			s.MakeNull(&p)
		} else {
			s.Make(&p, moves[rng.Next()%uint64(len(moves))])
		}
		checkTop(t, s, &p, "a move")
	}
}

func TestStackMovesAndNullMovesAllocateNothing(t *testing.T) {
	s := NewStack(toyNet(t), walkDepth)
	p := parsed(t, kiwipete)
	s.Reset(&p)
	moves := legal(&p)
	allocs := testing.AllocsPerRun(10, func() {
		for _, m := range moves {
			u := s.Make(&p, m)
			s.Evaluate(p.Side())
			s.Unmake(&p, m, u)
		}
		u := s.MakeNull(&p)
		s.UnmakeNull(&p, u)
	})
	if allocs != 0 {
		t.Fatalf("%v allocations a run, want 0", allocs)
	}
}

func FuzzTheStackEqualsARefresh(f *testing.F) {
	for i, fen := range stackFENs {
		f.Add(fen, uint64(i))
	}
	n := toyNet(f)
	f.Fuzz(func(t *testing.T, fen string, seed uint64) {
		p, err := board.ParseFEN(fen)
		if err != nil {
			return
		}
		s := NewStack(n, 2*fuzzPlies)
		s.Reset(&p)
		rng := chess.SplitMix(seed)
		playout(t, s, &p, &rng, fuzzPlies)
	})
}

func BenchmarkStackMakeUnmake(b *testing.B) {
	s := NewStack(toyNet(b), walkDepth)
	p := parsed(b, kiwipete)
	s.Reset(&p)
	var list board.MoveList
	p.GenerateLegal(&list)
	moves := list.Moves()
	for b.Loop() {
		for _, m := range moves {
			u := s.Make(&p, m)
			s.Unmake(&p, m, u)
		}
	}
}
