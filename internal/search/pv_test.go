package search

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

var (
	e2e4 = chess.NewMove(chess.E2, chess.E4, chess.Normal)
	d2d4 = chess.NewMove(chess.D2, chess.D4, chess.Normal)
	g1f3 = chess.NewMove(chess.G1, chess.F3, chess.Normal)
	e7e5 = chess.NewMove(chess.E7, chess.E5, chess.Normal)
)

func TestPreviousPVMoveIsSearchedFirstAtItsPly(t *testing.T) {
	var previous previousPV
	previous.keep([]chess.Move{g1f3, e7e5})
	moves := []chess.Move{e2e4, d2d4, g1f3}
	if !previous.putFirst(moves, 0) || !slices.Equal(moves, []chess.Move{g1f3, d2d4, e2e4}) {
		t.Fatalf("after putFirst at ply 0 the moves are %v, want g1f3 first", moves)
	}
}

func TestPreviousPVLeavesTheOrderAloneWhenItHasNoMoveThere(t *testing.T) {
	var previous previousPV
	previous.keep([]chess.Move{g1f3})
	for _, ply := range []int{0, 1} {
		moves := []chess.Move{e2e4, d2d4}
		if previous.putFirst(moves, ply) || !slices.Equal(moves, []chess.Move{e2e4, d2d4}) {
			t.Fatalf("at ply %d putFirst reordered %v", ply, moves)
		}
	}
}

func TestPVUpdateCopiesTheChildLineBehindTheMove(t *testing.T) {
	var table pvTable
	table.clear(2)
	table.update(2, e7e5)
	table.clear(1)
	table.update(1, g1f3)
	table.clear(0)
	table.update(0, e2e4)
	if got := table.line(); !slices.Equal(got, []chess.Move{e2e4, g1f3, e7e5}) {
		t.Fatalf("PV = %v, want e2e4 g1f3 e7e5", got)
	}
	table.clear(1)
	table.update(0, d2d4)
	if got := table.line(); !slices.Equal(got, []chess.Move{d2d4}) {
		t.Fatalf("PV after a leaf child = %v, want d2d4 alone", got)
	}
}
