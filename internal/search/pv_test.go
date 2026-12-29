package search

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

var (
	e2e4 = chess.NewMove(chess.E2, chess.E4, chess.Normal)
	d2d4 = chess.NewMove(chess.D2, chess.D4, chess.Normal)
	g1f3 = chess.NewMove(chess.G1, chess.F3, chess.Normal)
	e7e5 = chess.NewMove(chess.E7, chess.E5, chess.Normal)
)

func TestPreviousPVGivesItsMoveOnlyAlongThePV(t *testing.T) {
	var previous previousPV
	previous.keep([]chess.Move{g1f3, e7e5})
	tests := []struct {
		ply        int
		onPrevious bool
		want       chess.Move
	}{
		{0, true, g1f3},
		{1, true, e7e5},
		{1, false, noMove},
		{2, true, noMove},
	}
	for _, tt := range tests {
		if got := previous.moveAt(tt.ply, tt.onPrevious); got != tt.want {
			t.Fatalf("moveAt(%d, %v) = %v, want %v", tt.ply, tt.onPrevious, got, tt.want)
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
