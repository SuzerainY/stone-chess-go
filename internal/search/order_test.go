package search

import (
	"cmp"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	tableClass = iota
	pvClass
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
	"r3k2r/8/8/3p4/4P3/8/8/R3K2R w KQkq - 0 1",
}

type orderSpec struct {
	class, victim, attacker int
}

func victimOf(p *board.Position, m chess.Move) int {
	if m.Kind() == chess.EnPassant {
		return int(chess.Pawn)
	}
	if p.IsCapture(m) {
		return int(p.PieceOn(m.To()).Type())
	}
	return -1
}

func specOf(p *board.Position, m, pv, tableMove chess.Move) orderSpec {
	spec := orderSpec{victim: victimOf(p, m)}
	capture := spec.victim >= 0
	if capture {
		spec.attacker = int(p.PieceOn(m.From()).Type())
	}
	switch {
	case m == tableMove:
		spec.class = tableClass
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

func ordered(p *board.Position, moves []chess.Move, pv, tableMove chess.Move) []chess.Move {
	var order moveOrder
	order.fill(p, moves, pv, tableMove, noQuietScorer())
	got := make([]chess.Move, order.count)
	for i := range got {
		got[i] = order.next(i)
	}
	return got
}

func roadmapOrder(p *board.Position, moves []chess.Move, pv, tableMove chess.Move) []chess.Move {
	want := slices.Clone(moves)
	slices.SortStableFunc(want, func(a, b chess.Move) int {
		x, y := specOf(p, a, pv, tableMove), specOf(p, b, pv, tableMove)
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
		pv, tableMove := moves[len(moves)/2], moves[len(moves)/3]
		got, want := ordered(&p, moves, pv, tableMove), roadmapOrder(&p, moves, pv, tableMove)
		if !slices.Equal(got, want) {
			t.Fatalf("%q: ordered %v, want %v", fen, got, want)
		}
		for _, m := range moves {
			seen[specOf(&p, m, pv, tableMove).class]++
		}
	}
	if slices.Contains(seen[:], 0) {
		t.Fatalf("the positions miss an ordering class: %v", seen)
	}
}

func TestCastlingOrdersAsAQuietMove(t *testing.T) {
	p := positionAfter(t, orderFENs[3], "")
	quiet := orderKey(&p, chess.NewMove(chess.E1, chess.F1, chess.Normal))
	for _, m := range legalMoves(&p) {
		if m.Kind() == chess.Castling && orderKey(&p, m) != quiet {
			t.Errorf("%v orders with key %d, want %d like the quiet king move e1f1", m, orderKey(&p, m), quiet)
		}
	}
}

func TestWithoutAPVMoveTheOrderStartsWithTheBestCapture(t *testing.T) {
	p := positionAfter(t, orderFENs[0], "")
	if got := ordered(&p, legalMoves(&p), noMove, noMove)[0].String(); got != "b7c8q" {
		t.Fatalf("first move %s, want b7c8q, the queen-promoting capture of the queen", got)
	}
}

func TestTableMoveRanksFirstAndThePVMoveSecond(t *testing.T) {
	p := positionAfter(t, orderFENs[0], "")
	moves := legalMoves(&p)
	pv, tableMove := moves[len(moves)-1], moves[len(moves)-2]
	if got := ordered(&p, moves, pv, tableMove); got[0] != tableMove || got[1] != pv {
		t.Fatalf("order starts %v, want the table move %v then the PV move %v", got[:2], tableMove, pv)
	}
	if got := ordered(&p, moves, pv, pv); got[0] != pv || got[1].String() != "b7c8q" {
		t.Fatalf("order starts %v, want %v once, then the best capture", got[:2], pv)
	}
}

func TestOrderKeysKeepTheirBandsAroundTheQuietScoreLimit(t *testing.T) {
	lowestCapture := captureKeys[chess.Pawn][chess.King]
	highestCapture := captureKeys[chess.Queen][chess.Pawn]
	bands := []struct {
		name         string
		below, above int
	}{
		{"the highest quiet score and the second killer", quietScoreLimit, secondKillerKey},
		{"the second killer and the first", secondKillerKey, firstKillerKey},
		{"the first killer and a quiet queen promotion", firstKillerKey, queenPromotionKey},
		{"a quiet queen promotion and the lowest capture", queenPromotionKey, lowestCapture},
		{"the highest capture and its queen promotion", highestCapture, highestCapture + queenPromotionKey},
		{"the highest queen promotion and the PV move", highestCapture + queenPromotionKey, pvKey},
		{"the PV move and the table's move", pvKey, tableKey},
		{"the highest losing capture and the lowest quiet score", highestCapture - losingCaptureDrop, -quietScoreLimit},
		{
			"a capturing underpromotion and the lowest losing capture",
			highestCapture + underpromotionKey, lowestCapture - losingCaptureDrop,
		},
		{"a quiet underpromotion and the highest capturing one", underpromotionKey, highestCapture + underpromotionKey},
	}
	for _, b := range bands {
		if b.below >= b.above {
			t.Errorf("%s: %d is not below %d", b.name, b.below, b.above)
		}
	}
	if underpromotionKey+keyBias < 0 || uint64(tableKey+keyBias) >= 1<<(64-keyShift) {
		t.Fatalf("keys from %d to %d with bias %d do not fit the key field",
			underpromotionKey, tableKey, keyBias)
	}
}
