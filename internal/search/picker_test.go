package search

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const pickerPly = 3

var pickerFENs = []string{
	"4k3/8/8/8/8/8/3q4/R3K3 w - - 0 1",
	"k7/8/8/8/8/3n4/8/r3K2R w K - 0 1",
	"8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1",
	"3rk3/4P3/8/8/8/8/8/K7 w - - 0 1",
	"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
}

func pickerPositions(t *testing.T) []board.Position {
	t.Helper()
	var positions []board.Position
	for _, fen := range slices.Concat(suiteFENs, orderFENs, pickerFENs) {
		p := positionAfter(t, fen, "")
		positions = append(positions, p)
		for _, m := range legalMoves(&p) {
			child := p
			child.Make(m)
			positions = append(positions, child)
		}
	}
	return positions
}

func picked(s *Searcher, p *board.Position, tableMove, pv chess.Move) []chess.Move {
	order := &s.frames[pickerPly].order
	order.begin(tableMove, pv)
	rules := skipNothing
	var got []chess.Move
	for i := 0; order.has(i) || s.restock(p, order, 1, pickerPly, &rules); i++ {
		got = append(got, order.next(i))
	}
	return got
}

func filled(s *Searcher, p *board.Position, tableMove, pv chess.Move) []chess.Move {
	var order moveOrder
	quiet := s.quietScorerAt(p, pickerPly)
	order.fill(p, legalMoves(p), pv, tableMove, &quiet)
	got := make([]chess.Move, order.count)
	for i := range got {
		got[i] = order.next(i)
	}
	return got
}

type hintDraw struct {
	random *rand.Rand
}

func (d hintDraw) move(legal []chess.Move) chess.Move {
	if len(legal) == 0 || d.random.IntN(3) == 0 {
		return chess.Move(d.random.Uint32())
	}
	return legal[d.random.IntN(len(legal))]
}

func (d hintDraw) learn(s *Searcher, legal []chess.Move) {
	s.frames[pickerPly].killers = killerPair{d.move(legal), d.move(legal)}
	for i := range s.history {
		for j := range s.history[i] {
			s.history[i][j] = int32(d.random.IntN(2*historyLimit+1) - historyLimit)
		}
	}
}

func TestThePickerYieldsEveryLegalMoveOnceInTheOrderOfOneList(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	draw := hintDraw{random: rand.New(rand.NewPCG(5, 8))}
	checked := 0
	for _, p := range pickerPositions(t) {
		legal := legalMoves(&p)
		draw.learn(s, legal)
		tableMove, pv := draw.move(legal), draw.move(legal)
		got := picked(s, &p, tableMove, pv)
		if !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(legal))) {
			t.Fatalf("%q: picked %v, want each legal move once: %v", p.FEN(), got, legal)
		}
		if want := filled(s, &p, tableMove, pv); !slices.Equal(got, want) {
			t.Fatalf("%q, table %v, PV %v: picked %v, want the one-list order %v", p.FEN(), tableMove, pv, got, want)
		}
		if p.InCheck() {
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no position in check was picked from")
	}
}

func TestATableMoveFromAnotherPositionIsNeverPicked(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[0], "")
	foreign := chess.NewMove(chess.E7, chess.E5, chess.Normal)
	got := picked(s, &p, foreign, noMove)
	if slices.Contains(got, foreign) || len(got) != len(legalMoves(&p)) {
		t.Fatalf("picked %v with the table move %v, want only the %d legal moves", got, foreign, len(legalMoves(&p)))
	}
}

func TestKillersOrderOnlyTheGeneratedQuietMoves(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, orderFENs[0], "")
	capture := chess.NewMove(chess.E4, chess.D6, chess.Normal)
	if !p.IsCapture(capture) || !p.IsLegal(capture) {
		t.Fatalf("%v is not a legal capture in %q", capture, p.FEN())
	}
	tableMove := quietMoves(&p)[0]
	cases := []struct {
		name    string
		killers killerPair
	}{
		{"an illegal killer", killerPair{chess.NewMove(chess.A1, chess.H8, chess.Normal), noMove}},
		{"a killer that captures here", killerPair{capture, noMove}},
		{"a killer that is the table's move", killerPair{tableMove, noMove}},
	}
	for _, c := range cases {
		s.frames[pickerPly].killers = c.killers
		got := picked(s, &p, tableMove, noMove)
		if want := filled(s, &p, tableMove, noMove); !slices.Equal(got, want) || got[0] != tableMove {
			t.Errorf("%s: picked %v, want %v, starting with the table's move %v", c.name, got, want, tableMove)
		}
	}
}

func TestANodeIsScoredAsHavingNoMoveOnlyAfterEveryStage(t *testing.T) {
	cases := []struct {
		name, fen string
		noMove    bool
		want      int
	}{
		{"checkmate", "7k/6Q1/6K1/8/8/8/8/8 b - - 0 1", true, mated(pickerPly)},
		{"stalemate", "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", true, Draw},
		{"a lone legal move behind a foreign table move", "7k/8/6K1/8/8/8/8/6Q1 b - - 0 1", false, 0},
	}
	foreign := chess.NewMove(chess.H8, chess.H7, chess.Normal)
	for _, c := range cases {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		p := positionAfter(t, c.fen, "")
		s.assess(&p, pickerPly)
		got := s.moves(&p, 1, pickerPly, -Infinity, Infinity, false, foreign)
		searched := s.frames[pickerPly].order.count
		if c.noMove && (got != c.want || searched != 0) {
			t.Errorf("%s: scored %d after %d moves, want %d after none", c.name, got, searched, c.want)
		}
		if !c.noMove && searched != 1 {
			t.Errorf("%s: %d moves searched, want the one legal move", c.name, searched)
		}
	}
}
