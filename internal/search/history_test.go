package search

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func noQuietScorer(p *board.Position) *quietScorer {
	var none historyTable
	var zero contRow
	return &quietScorer{history: &none[chess.White], before: [contPlies]*contRow{&zero, &zero}, pieces: p}
}

func orderedWith(p *board.Position, moves []chess.Move, quiet *quietScorer) []chess.Move {
	var order moveOrder
	order.fill(p, moves, noMove, noMove, quiet)
	got := make([]chess.Move, order.count)
	for i := range got {
		got[i] = order.next(i)
	}
	return got
}

func quietMoves(p *board.Position) []chess.Move {
	return slices.DeleteFunc(legalMoves(p), func(m chess.Move) bool { return !isQuiet(p, m) })
}

func TestOnlyQuietMovesHaveTheQuietKey(t *testing.T) {
	for _, fen := range slices.Concat(suiteFENs, orderFENs) {
		p := positionAfter(t, fen, "")
		for _, m := range legalMoves(&p) {
			if got := orderKey(&p, m) == quietKey; got != isQuiet(&p, m) {
				t.Errorf("%q: %v has the quiet key %v, but isQuiet says %v", fen, m, got, isQuiet(&p, m))
			}
		}
	}
}

func TestKillersOrderAfterQuietQueenPromotionsAndBeforeOtherQuietMoves(t *testing.T) {
	p := positionAfter(t, orderFENs[0], "")
	quiets := quietMoves(&p)
	quiet := noQuietScorer(&p)
	quiet.killers = killerPair{quiets[len(quiets)-1], quiets[len(quiets)-2]}
	got := orderedWith(&p, legalMoves(&p), quiet)
	first, second := slices.Index(got, quiet.killers[0]), slices.Index(got, quiet.killers[1])
	for i, m := range got {
		before := !isQuiet(&p, m) && orderKey(&p, m) > quietKey
		if before && i > first || isQuiet(&p, m) && m != quiet.killers[0] && m != quiet.killers[1] && i < second {
			t.Fatalf("order %v: %v at %d is on the wrong side of the killers at %d and %d", got, m, i, first, second)
		}
	}
	if second != first+1 {
		t.Fatalf("order %v: the second killer is at %d, want %d, right after the first", got, second, first+1)
	}
}

func TestOtherQuietMovesOrderByHistoryHighestFirst(t *testing.T) {
	p := positionAfter(t, suiteFENs[1], "")
	quiet := noQuietScorer(&p)
	quiets := quietMoves(&p)
	for i, m := range quiets {
		quiet.history[butterfly(m)] = int32((i*7919)%201 - 100)
	}
	var got []chess.Move
	for _, m := range orderedWith(&p, legalMoves(&p), quiet) {
		if isQuiet(&p, m) {
			got = append(got, m)
		}
	}
	if !slices.IsSortedFunc(got, func(a, b chess.Move) int {
		return int(quiet.history[butterfly(b)] - quiet.history[butterfly(a)])
	}) {
		t.Fatalf("quiet moves in order %v are not sorted by history, highest first", got)
	}
}

func TestAKillerThatCapturesHereOrdersAsACapture(t *testing.T) {
	p := positionAfter(t, orderFENs[0], "")
	plain := chess.NewMove(chess.E4, chess.F6, chess.Normal)
	quiet := noQuietScorer(&p)
	quiet.killers = killerPair{plain, noMove}
	want := orderedWith(&p, legalMoves(&p), noQuietScorer(&p))
	if got := orderedWith(&p, legalMoves(&p), quiet); !slices.Equal(got, want) {
		t.Fatalf("a capturing killer %v changed the order to %v, want %v", plain, got, want)
	}
}

func TestAKillerPairKeepsTheLastTwoDistinctMoves(t *testing.T) {
	a := chess.NewMove(chess.E2, chess.E4, chess.Normal)
	b := chess.NewMove(chess.G1, chess.F3, chess.Normal)
	var k killerPair
	for _, step := range []struct {
		add  chess.Move
		want killerPair
	}{
		{a, killerPair{a, noMove}},
		{b, killerPair{b, a}},
		{b, killerPair{b, a}},
		{a, killerPair{a, b}},
	} {
		k.add(step.add)
		if k != step.want {
			t.Fatalf("after adding %v the killers are %v, want %v", step.add, k, step.want)
		}
	}
}

func TestHistoryDeltaIsTheDepthSquaredUpTo400(t *testing.T) {
	for depth, want := range map[int]int{1: 1, 5: 25, 19: 361, 20: 400, 21: 400, MaxPly: 400} {
		if got := historyDelta(depth); got != want {
			t.Errorf("historyDelta(%d) = %d, want %d", depth, got, want)
		}
	}
}

func TestHistoryRewardRaisesAndPenaltyLowers(t *testing.T) {
	var h historyTable
	m := chess.NewMove(chess.E2, chess.E4, chess.Normal)
	h.reward(chess.White, m, 25)
	if got := h[chess.White][butterfly(m)]; got != historyScale*25 {
		t.Fatalf("a first reward of 25 gives %d, want %d", got, historyScale*25)
	}
	if h[chess.Black][butterfly(m)] != 0 {
		t.Fatal("a reward for White changed Black's entry")
	}
	h.reward(chess.White, m, -25)
	if got := h[chess.White][butterfly(m)]; got >= historyScale*25 {
		t.Fatalf("a penalty left the entry at %d, want below %d", got, historyScale*25)
	}
}

func TestHistoryStaysWithinItsLimitBelowTheKillers(t *testing.T) {
	if historyLimit >= secondKillerKey || firstKillerKey >= queenPromotionKey {
		t.Fatalf("history limit %d, killers %d and %d, queen promotion %d are not in order",
			historyLimit, secondKillerKey, firstKillerKey, queenPromotionKey)
	}
	random := rand.New(rand.NewPCG(1, 2))
	var h historyTable
	m := chess.NewMove(chess.D2, chess.D4, chess.Normal)
	for range 100_000 {
		delta := historyDelta(1 + random.IntN(30))
		if random.IntN(3) == 0 {
			delta = -delta
		}
		h.reward(chess.White, m, delta)
		if e := h[chess.White][butterfly(m)]; e > historyLimit || e < -historyLimit {
			t.Fatalf("the entry reached %d, outside ±%d", e, historyLimit)
		}
	}
}

func holdsKillers(s *Searcher) bool {
	for i := range s.frames {
		if s.frames[i].killers != (killerPair{}) {
			return true
		}
	}
	return false
}

func cutoffOrder(t *testing.T, p *board.Position) (*moveOrder, int) {
	t.Helper()
	const quietsBefore = 2
	order := &moveOrder{}
	order.fill(p, legalMoves(p), noMove, noMove, noQuietScorer(p))
	quiets := 0
	for i := range order.count {
		if !isQuiet(p, order.next(i)) {
			continue
		}
		if quiets == quietsBefore {
			return order, i
		}
		quiets++
	}
	t.Fatalf("fewer than %d quiet moves", quietsBefore+1)
	return nil, 0
}

func TestAQuietCutoffTeachesTheKillersAndTheHistory(t *testing.T) {
	const depth, ply = 6, 3
	p := positionAfter(t, suiteFENs[1], "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	order, cut := cutoffOrder(t, &p)
	s.recordCutoff(&p, order, cut, depth, ply)
	m := order.searched(cut)
	if killers := s.frames[ply].killers; killers[0] != m {
		t.Fatalf("the killers are %v, want %v first", killers, m)
	}
	if got := s.history[p.Side()][butterfly(m)]; got <= 0 {
		t.Fatalf("the cutoff move's history is %d, want above 0", got)
	}
	for i := range cut {
		tried := order.searched(i)
		got := s.history[p.Side()][butterfly(tried)]
		if isQuiet(&p, tried) && got >= 0 || !isQuiet(&p, tried) && got != 0 {
			t.Fatalf("%v, searched before the cutoff, has history %d", tried, got)
		}
	}
}

func TestACaptureCutoffTeachesNothing(t *testing.T) {
	p := positionAfter(t, suiteFENs[1], "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	order := &moveOrder{}
	order.fill(&p, legalMoves(&p), noMove, noMove, noQuietScorer(&p))
	if m := order.next(0); isQuiet(&p, m) {
		t.Fatalf("the first move %v is quiet, want a capture", m)
	}
	s.recordCutoff(&p, order, 0, 6, 3)
	if holdsKillers(s) || s.history != (historyTable{}) || s.cont.table != (contTable{}) {
		t.Fatal("a capture's cutoff changed the killers, the history or the continuation rows")
	}
}

func TestASearchStartsWithNoKillers(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	s.Search(&p, &Limits{Depth: 4, Nodes: NoNodeLimit})
	if !holdsKillers(s) {
		t.Fatal("a depth-4 search left no killer, so this test cannot show they are cleared")
	}
	s.Search(&p, &Limits{Depth: 1, Nodes: NoNodeLimit})
	if holdsKillers(s) {
		t.Fatal("a depth-1 search, which cuts off nowhere, still holds the last search's killers")
	}
}

func TestNewGameForgetsTheHistory(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	s.Search(&p, &Limits{Depth: 4, Nodes: NoNodeLimit})
	if s.history == (historyTable{}) {
		t.Fatal("a depth-4 search learnt no history, so this test cannot show NewGame clears it")
	}
	s.NewGame()
	if s.history != (historyTable{}) {
		t.Fatal("NewGame kept the history")
	}
}
