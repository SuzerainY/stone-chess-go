package search

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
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
	order := &s.frameAt(pickerPly).order
	order.begin(tableMove, pv, p.InCheck())
	rules := skipNothing
	var got []chess.Move
	for i := 0; s.pick(p, order, i, 1, pickerPly, &rules); i++ {
		got = append(got, order.searched(i))
	}
	return got
}

func filled(s *Searcher, p *board.Position, tableMove, pv chess.Move) []chess.Move {
	var order moveOrder
	quiet := s.quietScorerAt(p, pickerPly)
	order.fill(p, legalMoves(p), pv, tableMove, &quiet)
	keyLosingCapturesLast(p, &order)
	got := make([]chess.Move, order.count)
	for i := range got {
		got[i] = order.next(i)
	}
	return got
}

func keyLosingCapturesLast(p *board.Position, order *moveOrder) {
	if p.InCheck() {
		return
	}
	for i := range order.count {
		m := order.searched(i)
		if order.key(i) < pvKey && p.IsCapture(m) && m.Kind() != chess.Promotion && !see(p, m, 0) {
			order.entries[i] -= losingEntryDrop
		}
	}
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
	s.frameAt(pickerPly).killers = killerPair{d.move(legal), d.move(legal)}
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

func TestOnlyPlainCapturesOutOfCheckAreCheckedForALosingExchange(t *testing.T) {
	lowest, highest := captureKeys[chess.Pawn][chess.King], captureKeys[chess.Queen][chess.Pawn]
	cases := []struct {
		name string
		band captureBand
		key  int
		want bool
	}{
		{"the lowest capture", capturesToDefer(false), lowest, true},
		{"the highest capture", capturesToDefer(false), highest, true},
		{"the first key below the captures", capturesToDefer(false), lowest - 1, false},
		{"the first key above the captures", capturesToDefer(false), highest + 1, false},
		{"a capturing queen promotion", capturesToDefer(false), highest + queenPromotionKey, false},
		{"the PV move", capturesToDefer(false), pvKey, false},
		{"a capture in check", capturesToDefer(true), lowest, false},
	}
	for _, c := range cases {
		if got := c.band.holds(c.key); got != c.want {
			t.Errorf("%s: key %d checked %v, want %v", c.name, c.key, got, c.want)
		}
	}
}

const kindsOfMoveFEN = "r6k/1P6/2p1p3/3p2N1/8/8/8/3Q3K w - - 0 1"

func TestThePickerPutsEachKindOfMoveInItsPlace(t *testing.T) {
	places := map[string]int{
		"b7a8q": 0, "g5e6": 1, "b7b8q": 2, "d1d3": 3, "d1d5": 5,
		"b7a8r": 6, "b7a8b": 6, "b7a8n": 6, "b7b8r": 7, "b7b8b": 7, "b7b8n": 7,
	}
	const quietPlace = 4
	placeOf := func(m chess.Move) int {
		if place, ok := places[m.String()]; ok {
			return place
		}
		return quietPlace
	}
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, kindsOfMoveFEN, "")
	s.frameAt(pickerPly).killers = killerPair{legalMove(t, &p, "d1d3"), noMove}
	got := picked(s, &p, noMove, noMove)
	inPlace := slices.IsSortedFunc(got, func(a, b chess.Move) int { return cmp.Compare(placeOf(a), placeOf(b)) })
	if len(got) != len(legalMoves(&p)) || !inPlace {
		t.Fatalf("picked %v, want the queen promotions and good capture, the killer, the quiet moves, "+
			"the losing capture, then the underpromotions", got)
	}
}

func TestAHintedLosingCaptureIsPickedFirstAndOnce(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, kindsOfMoveFEN, "")
	losing := legalMove(t, &p, "d1d5")
	for _, h := range []hints{{table: losing}, {pv: losing}} {
		got := picked(s, &p, h.table, h.pv)
		if got[0] != losing || slices.Index(got[1:], losing) >= 0 {
			t.Errorf("hints %+v: picked %v, want %v first and only once", h, got, losing)
		}
	}
}

func TestInCheckALosingCaptureKeepsItsPlaceBeforeTheQuietMoves(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, "4k3/8/8/3p4/4r3/3Q4/8/4K3 w - - 0 1", "")
	losing := legalMove(t, &p, "d3e4")
	if !p.InCheck() || see(&p, losing, 0) {
		t.Fatalf("%q must be in check with %v losing material", p.FEN(), losing)
	}
	if got := picked(s, &p, noMove, noMove); got[0] != losing {
		t.Errorf("picked %v, want the losing capture %v first, as one list orders it", got, losing)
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
		s.frameAt(pickerPly).killers = c.killers
		got := picked(s, &p, tableMove, noMove)
		if want := filled(s, &p, tableMove, noMove); !slices.Equal(got, want) || got[0] != tableMove {
			t.Errorf("%s: picked %v, want %v, starting with the table's move %v", c.name, got, want, tableMove)
		}
	}
}

func TestANodeIsScoredAsHavingNoMoveOnlyAfterEveryStage(t *testing.T) {
	cases := []struct {
		name, fen string
		searched  int
		want      int
	}{
		{"checkmate", "7k/6Q1/6K1/8/8/8/8/8 b - - 0 1", 0, mated(pickerPly)},
		{"stalemate", "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", 0, Draw},
		{"a lone legal move behind a foreign table move", "7k/8/6K1/8/8/8/8/6Q1 b - - 0 1", 1, 0},
	}
	foreign := chess.NewMove(chess.H8, chess.H7, chess.Normal)
	for _, c := range cases {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		p := positionAfter(t, c.fen, "")
		s.assess(&p, pickerPly)
		got := s.moves(&p, 1, pickerPly, -Infinity, Infinity, false, foreign)
		searched := s.frameAt(pickerPly).order.count
		if searched != c.searched || c.searched == 0 && got != c.want {
			t.Errorf("%s: scored %d after %d moves, want %d moves searched, and %d if none",
				c.name, got, searched, c.searched, c.want)
		}
	}
}

func TestANodeWithOnlyLosingCapturesSearchesThemAll(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, "k7/8/8/8/p7/1p1p1n1p/2p5/N6K w - - 0 1", "")
	legal := legalMoves(&p)
	for _, m := range legal {
		if !p.IsCapture(m) || see(&p, m, 0) {
			t.Fatalf("%v in %q is not a losing capture", m, p.FEN())
		}
	}
	s.assess(&p, pickerPly)
	got := s.moves(&p, 1, pickerPly, -Infinity, Infinity, false, noMove)
	if searched := s.frameAt(pickerPly).order.count; searched != len(legal) || got == mated(pickerPly) {
		t.Errorf("scored %d after %d moves, want each of the %d losing captures searched", got, searched, len(legal))
	}
}
