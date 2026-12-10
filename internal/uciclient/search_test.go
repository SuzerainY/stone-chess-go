package uciclient

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func TestSearchSendsThePositionMovesAndLimit(t *testing.T) {
	cases := []struct {
		name string
		pos  Position
		lim  Limit
		want string
	}{
		{"nodes from a FEN", Position{FEN: startFEN}, Nodes(1000), "position fen " + startFEN + "\ngo nodes 1000"},
		{
			"depth after moves",
			Position{FEN: startFEN, Moves: []string{"e2e4", "e7e5"}},
			Depth(7),
			"position fen " + startFEN + " moves e2e4 e7e5\ngo depth 7",
		},
		{
			"nodes on chosen root moves",
			Position{FEN: startFEN},
			Nodes(10).SearchMoves("g1f3", "d2d4"),
			"position fen " + startFEN + "\ngo nodes 10 searchmoves g1f3 d2d4",
		},
		{
			"depth with a node cap on a chosen root move",
			Position{FEN: startFEN},
			DepthAndNodes(20, 20_000_000).SearchMoves("g1f3"),
			"position fen " + startFEN + "\ngo depth 20 nodes 20000000 searchmoves g1f3",
		},
		{
			"a zero node cap sends none",
			Position{FEN: startFEN},
			DepthAndNodes(5, 0),
			"position fen " + startFEN + "\ngo depth 5",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expected := "expect " + strings.ReplaceAll(c.want, "\n", "\nexpect ") + "\n"
			e := newFake(t, handshake+expected+"send bestmove e2e4\n"+quit)
			if _, err := e.Search(testContext(t), c.pos, c.lim); err != nil {
				t.Errorf("Search = %v, want nil", err)
			}
		})
	}
}

func TestSearchMovesKeepsItsOwnCopy(t *testing.T) {
	moves := []string{"g1f3"}
	lim := Nodes(1).SearchMoves(moves...)
	moves[0] = "a2a3"
	if got, want := lim.command(), "go nodes 1 searchmoves g1f3"; got != want {
		t.Errorf("command() = %q, want %q", got, want)
	}
}

func TestSearchKeepsTheLastExactLineOfEachMultiPV(t *testing.T) {
	e := newFake(t, handshake+`expect position fen `+startFEN+`
expect go depth 2
send info depth 1 seldepth 1 multipv 1 score cp 10 nodes 20 time 1 pv e2e4
send info depth 1 seldepth 1 multipv 2 score cp 5 nodes 40 time 1 pv d2d4
send info depth 2 currmove e2e4 currmovenumber 1
send info depth 2 seldepth 4 multipv 1 score cp 60 lowerbound nodes 90 time 2 pv e2e4
send info depth 2 seldepth 3 multipv 1 score cp 20 nodes 120 nps 60000 hashfull 1 tbhits 0 time 2 pv e2e4 e7e5
send info string thinking hard
send info depth 2 seldepth 5 multipv 2 score mate -3 upperbound nodes 150 time 3 pv d2d4
send bestmove e2e4 ponder e7e5
`+quit)
	got, err := e.Search(testContext(t), Position{FEN: startFEN}, Depth(2))
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	want := Result{BestMove: "e2e4", Ponder: "e7e5", Lines: []Line{
		{
			Depth: 2, SelDepth: 3, Nodes: 120, Time: 2 * time.Millisecond, Score: Score{value: 20},
			PV: []string{"e2e4", "e7e5"},
		},
		{Depth: 1, SelDepth: 1, Nodes: 40, Time: time.Millisecond, Score: Score{value: 5}, PV: []string{"d2d4"}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Search = %+v, want %+v", got, want)
	}
}

func TestSearchReadsMateScores(t *testing.T) {
	e := newFake(t, handshake+searchStart+"send info depth 3 score mate -2 pv a1a2\nsend bestmove a1a2\n"+quit)
	got, err := e.Search(testContext(t), endgame, Nodes(1))
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if n, ok := got.Lines[0].Score.Mate(); !ok || n != -2 {
		t.Errorf("Mate() = %d, %t; want -2, true", n, ok)
	}
	if _, ok := got.Lines[0].Score.CP(); ok {
		t.Error("a mate score also reads as centipawns")
	}
}

func TestLinesEndAtTheFirstMultiPVTheEngineNeverScored(t *testing.T) {
	e := newFake(t, handshake+searchStart+`send info depth 1 multipv 1 score cp 1 pv a1a2
send info depth 1 multipv 3 score cp 0 pv a1b1
send bestmove a1a2
`+quit)
	got, err := e.Search(testContext(t), endgame, Nodes(1))
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(got.Lines) != 1 {
		t.Errorf("got %d lines, want 1: %+v", len(got.Lines), got.Lines)
	}
}

func TestSearchReadsAPVLongerThan64KiB(t *testing.T) {
	pv := slices.Repeat([]string{"a1a2", "a2a1"}, 10000)
	e := newFake(t, handshake+searchStart+"send info depth 1 score cp 0 pv "+strings.Join(pv, " ")+
		"\nsend bestmove a1a2\n"+quit)
	got, err := e.Search(testContext(t), endgame, Nodes(1))
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if !slices.Equal(got.Lines[0].PV, pv) {
		t.Errorf("PV has %d moves, want %d", len(got.Lines[0].PV), len(pv))
	}
}

func TestBestmoveIsKeptAsWritten(t *testing.T) {
	for _, best := range []string{"0000", "(none)"} {
		t.Run(best, func(t *testing.T) {
			e := newFake(t, handshake+searchStart+"send info string no legal move\nsend bestmove "+best+"\n"+quit)
			got, err := e.Search(testContext(t), endgame, Nodes(1))
			if err != nil {
				t.Fatalf("Search: %v", err)
			}
			if got.BestMove != best || got.Ponder != "" || len(got.Lines) != 0 {
				t.Errorf("Search = %+v, want only bestmove %q", got, best)
			}
		})
	}
}

func TestAMalformedBestmoveIsAProtocolError(t *testing.T) {
	malformed := []string{
		"bestmove", "bestmove e2e4 e7e5", "bestmove e2e4 ponder", "bestmove a b c d", "bestmove e2e4 then e7e5",
	}
	for _, line := range malformed {
		t.Run(line, func(t *testing.T) {
			e := newFake(t, handshake+searchStart+"send "+line+"\nhang\n")
			if _, err := e.Search(testContext(t), endgame, Nodes(1)); !errors.Is(err, ErrProtocol) {
				t.Errorf("Search = %v, want ErrProtocol", err)
			}
		})
	}
}
