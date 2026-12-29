package gamereview

import (
	"errors"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func TestReadResultKeepsEightPliesOfThePVInSAN(t *testing.T) {
	pv := []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3", "g8f6", "f3g1", "f6g8", "g1f3"}
	result := uciclient.Result{BestMove: "g1f3", Lines: []uciclient.Line{{Depth: 20, PV: pv}}}
	e, err := readResult(startFEN, &result)
	want := oracleEval{depth: 20, best: "g1f3", pv: "Nf3 Nf6 Ng1 Ng8 Nf3 Nf6 Ng1 Ng8"}
	if err != nil || e != want {
		t.Errorf("readResult = %+v, %v; want %+v", e, err, want)
	}
}

func TestReadResultRejectsWhatTheOracleCannotMean(t *testing.T) {
	cases := []struct {
		name   string
		result uciclient.Result
		want   error
	}{
		{"no score", uciclient.Result{BestMove: "e2e4"}, errNoScore},
		{"illegal bestmove", uciclient.Result{BestMove: "e2e5", Lines: []uciclient.Line{{}}}, errOracleMove},
		{"null bestmove", uciclient.Result{BestMove: "0000", Lines: []uciclient.Line{{}}}, errOracleMove},
		{
			"illegal pv move",
			uciclient.Result{BestMove: "e2e4", Lines: []uciclient.Line{{PV: []string{"e2e4", "e2e4"}}}},
			errOracleMove,
		},
	}
	for _, c := range cases {
		if _, err := readResult(startFEN, &c.result); !errors.Is(err, c.want) {
			t.Errorf("%s: readResult = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestTerminalPositionsScoreByTheirRule(t *testing.T) {
	mated := score{cp: -scoreClamp, isMate: true}
	cases := []struct {
		name     string
		state    finalState
		terminal bool
		score    score
	}{
		{"checkmate", finalState{inCheck: true}, true, mated},
		{"checkmate at fifty", finalState{inCheck: true, halfmove: fiftyMovePlies}, true, mated},
		{"stalemate", finalState{}, true, score{}},
		{"threefold", finalState{legal: 3, repetitions: threefoldCount}, true, score{}},
		{"fifty", finalState{legal: 3, halfmove: fiftyMovePlies}, true, score{}},
		{"insufficient", finalState{legal: 3, insufficient: true}, true, score{}},
		{
			"play on",
			finalState{legal: 3, halfmove: fiftyMovePlies - 1, repetitions: threefoldCount - 1},
			false,
			score{},
		},
	}
	for _, c := range cases {
		if got := terminal(&c.state); got != c.terminal {
			t.Errorf("%s: terminal = %t, want %t", c.name, got, c.terminal)
		}
		if got := ruleScore(&c.state); c.terminal && got != c.score {
			t.Errorf("%s: ruleScore = %+v, want %+v", c.name, got, c.score)
		}
	}
}

func TestOracleMovesReadCastlesAsTheKingsMove(t *testing.T) {
	p, err := board.ParseFEN("r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		text string
		want chess.Move
		ok   bool
	}{
		{"e1g1", chess.NewMove(chess.E1, chess.H1, chess.Castling), true},
		{"e1c1", chess.NewMove(chess.E1, chess.A1, chess.Castling), true},
		{"e1h1", 0, false},
		{"e1a1", 0, false},
	}
	for _, c := range cases {
		if got, ok := legalMove(&p, c.text); got != c.want || ok != c.ok {
			t.Errorf("legalMove(%q) = %v, %v; want %v, %v", c.text, got, ok, c.want, c.ok)
		}
	}
}
