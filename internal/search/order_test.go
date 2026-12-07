package search

import (
	"cmp"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	pvClass = iota
	queenPromotingCaptureClass
	captureClass
	quietQueenPromotionClass
	quietClass
	underpromotionClass
	numOrderClasses
)

var orderFENs = []string{
	"r1q1k3/1P6/3p1b2/8/4N3/8/5Q2/4K3 w - - 0 1",
	"8/8/3k4/8/2pP4/8/8/4K3 b - d3 0 1",
	"r3k3/1P6/8/8/3n4/8/6p1/4K2R b K - 0 1",
}

type orderSpec struct {
	class, victim, attacker int
}

func victimOf(p *board.Position, m chess.Move) int {
	if m.Kind() == chess.EnPassant {
		return int(chess.Pawn)
	}
	if victim := p.PieceOn(m.To()); victim != chess.NoPiece {
		return int(victim.Type())
	}
	return -1
}

func specOf(p *board.Position, m, pv chess.Move) orderSpec {
	spec := orderSpec{victim: victimOf(p, m)}
	capture := spec.victim >= 0
	if capture {
		spec.attacker = int(p.PieceOn(m.From()).Type())
	}
	switch {
	case m == pv:
		spec.class = pvClass
	case m.Kind() == chess.Promotion && m.Promotion() != chess.Queen:
		spec.class = underpromotionClass
	case m.Kind() == chess.Promotion && capture:
		spec.class = queenPromotingCaptureClass
	case m.Kind() == chess.Promotion:
		spec.class = quietQueenPromotionClass
	case capture:
		spec.class = captureClass
	default:
		spec.class = quietClass
	}
	return spec
}

func ordered(p *board.Position, moves []chess.Move, pv chess.Move) []chess.Move {
	var order moveOrder
	order.fill(p, moves, pv)
	got := make([]chess.Move, order.count)
	for i := range got {
		got[i] = order.next(i)
	}
	return got
}

func roadmapOrder(p *board.Position, moves []chess.Move, pv chess.Move) []chess.Move {
	want := slices.Clone(moves)
	slices.SortStableFunc(want, func(a, b chess.Move) int {
		x, y := specOf(p, a, pv), specOf(p, b, pv)
		return cmp.Or(cmp.Compare(x.class, y.class), cmp.Compare(y.victim, x.victim),
			cmp.Compare(x.attacker, y.attacker))
	})
	return want
}

func TestMovesAreOrderedByTheRoadmapThenByGeneration(t *testing.T) {
	var seen [numOrderClasses]int
	for _, fen := range slices.Concat(suiteFENs, orderFENs) {
		p := positionAfter(t, fen, "")
		moves := legalMoves(&p)
		pv := moves[len(moves)/2]
		got, want := ordered(&p, moves, pv), roadmapOrder(&p, moves, pv)
		if !slices.Equal(got, want) {
			t.Fatalf("%q: ordered %v, want %v", fen, got, want)
		}
		for _, m := range moves {
			seen[specOf(&p, m, pv).class]++
		}
	}
	if slices.Contains(seen[:], 0) {
		t.Fatalf("the positions miss an ordering class: %v", seen)
	}
}

func TestWithoutAPVMoveTheOrderStartsWithTheBestCapture(t *testing.T) {
	p := positionAfter(t, orderFENs[0], "")
	if got := ordered(&p, legalMoves(&p), noMove)[0].String(); got != "b7c8q" {
		t.Fatalf("first move %s, want b7c8q, the queen-promoting capture of the queen", got)
	}
}
