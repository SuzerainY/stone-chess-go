package search

import (
	"reflect"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

func TestReductionTableIsTheTruncatedLogFormulaFromDepthThreeAndTheFourthMovePlusOneWhenNotImproving(
	t *testing.T,
) {
	cases := []struct {
		depth, move int
		want        uint8
		inTable     bool
	}{
		{2, board.MaxMoves - 1, 0, false},
		{3, 2, 0, false},
		{4, 2, 0, false},
		{3, 3, 1, true},
		{3, 29, 1, true},
		{3, 30, 2, true},
		{5, 8, 1, true},
		{8, 10, 2, true},
		{MaxPly, board.MaxMoves - 1, 12, true},
	}
	for _, c := range cases {
		stalled := c.want
		if c.inTable {
			stalled++
		}
		want := [improvements]uint8{notImproving: stalled, improving: c.want}
		for trend := range improvements {
			if got := lateMoveReductions[trend][c.depth][c.move]; got != want[trend] {
				t.Errorf("improvement %d, depth %d, move index %d: reduction %d, want %d",
					trend, c.depth, c.move, got, want[trend])
			}
		}
	}
}

const (
	quietMovesFEN = "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1"
	castlingFEN   = "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1"
	enPassantFEN  = "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1"
	promotionFEN  = "1r6/P6k/8/8/8/8/8/K7 w - - 0 1"
	capturingFEN  = "4k3/8/2p5/3p4/4P3/8/8/4K3 w - - 0 1"
)

type moveClassCase struct {
	name, fen, move             string
	history                     int32
	killer, previous, tableMove bool
	reducible                   bool
}

func filledKey(t *testing.T, c *moveClassCase) int {
	t.Helper()
	p := positionAfter(t, c.fen, "")
	m := legalMove(t, &p, c.move)
	var history [butterflySize]int32
	history[butterfly(m)] = c.history
	quiet := quietScorer{history: &history}
	previous, table := noMove, noMove
	if c.killer {
		quiet.killers[0] = m
	}
	if c.previous {
		previous = m
	}
	if c.tableMove {
		table = m
	}
	var order moveOrder
	order.fill(&p, legalMoves(&p), previous, table, &quiet)
	for i := range order.count {
		if order.searched(i) == m {
			return order.key(i)
		}
	}
	t.Fatalf("%s: %s is not in the order", c.name, c.move)
	return 0
}

func TestOnlyQuietMovesThatAreNeitherKillersNorFirstAreReducible(t *testing.T) {
	cases := []moveClassCase{
		{
			name: "a quiet move with the lowest history", fen: quietMovesFEN, move: "e2e3",
			history: -historyLimit, reducible: true,
		},
		{
			name: "a quiet move with the highest history", fen: quietMovesFEN, move: "e2e3",
			history: historyLimit, reducible: true,
		},
		{name: "castling", fen: castlingFEN, move: "e1g1", reducible: true},
		{name: "a killer", fen: quietMovesFEN, move: "e2e3", killer: true},
		{
			name: "a killer that is also the table's move", fen: quietMovesFEN, move: "e2e3",
			killer: true, tableMove: true,
		},
		{name: "the table's move", fen: quietMovesFEN, move: "e2e3", tableMove: true},
		{name: "the previous variation's move", fen: quietMovesFEN, move: "e2e3", previous: true},
		{name: "en passant", fen: enPassantFEN, move: "e5d6"},
		{name: "a capture", fen: capturingFEN, move: "e4d5"},
		{name: "a queen promotion", fen: promotionFEN, move: "a7a8q"},
		{name: "an underpromotion", fen: promotionFEN, move: "a7a8n"},
		{name: "a capturing underpromotion", fen: promotionFEN, move: "a7b8r"},
	}
	for i := range cases {
		c := &cases[i]
		if key := filledKey(t, c); orderedByHistory(key) != c.reducible {
			t.Errorf("%s: key %d reducible %v, want %v", c.name, key, orderedByHistory(key), c.reducible)
		}
	}
}

func orderWithKeyAt(i, key int) *moveOrder {
	var order moveOrder
	order.count = i + 1
	order.entries[i] = uint64(key+keyBias) << keyShift
	return &order
}

type childDepthCase struct {
	name            string
	depth, move     int
	pvNode, inCheck bool
	stalled         bool
	key             int
	extended        bool
	want            int
}

func childDepthOf(t *testing.T, s *Searcher, c *childDepthCase) int {
	t.Helper()
	const ply, alpha = 1, 0
	beta := alpha + 1
	if c.pvNode {
		beta = Infinity
	}
	s.frameAt(ply).inCheck = c.inCheck
	s.frameAt(ply).improvement = improving
	if c.stalled {
		s.frameAt(ply).improvement = notImproving
	}
	full := c.depth - 1
	if c.extended {
		full = c.depth
	}
	return s.childDepth(orderWithKeyAt(c.move, c.key), c.move, c.depth, full, ply, alpha, beta)
}

func TestReducedDepthFollowsTheTableTheNodeAndTheMove(t *testing.T) {
	cases := []childDepthCase{
		{name: "depth 3, move 4", depth: 3, move: 3, want: 1},
		{name: "depth 3, move 4, at a PV node", depth: 3, move: 3, pvNode: true, want: 2},
		{name: "depth 8, move 3", depth: 8, move: 2, want: 7},
		{name: "depth 2, the last move", depth: 2, move: board.MaxMoves - 1, want: 1},
		{name: "depth 3, move 31, kept at depth 1", depth: 3, move: 30, want: 1},
		{name: "depth 3, move 31, at a PV node", depth: 3, move: 30, pvNode: true, want: 1},
		{name: "depth 8, move 11", depth: 8, move: 10, want: 5},
		{name: "depth 8, move 11, at a PV node", depth: 8, move: 10, pvNode: true, want: 6},
		{name: "depth 8, move 11, at a node in check", depth: 8, move: 10, inCheck: true, want: 7},
		{name: "depth 8, move 11, in check, extended", depth: 8, move: 10, inCheck: true, extended: true, want: 8},
		{name: "depth 8, move 11, a killer", depth: 8, move: 10, key: firstKillerKey, want: 7},
		{name: "depth 8, move 11, a capture", depth: 8, move: 10, key: captureKey, want: 7},
		{name: "not improving, depth 3, move 4, kept at depth 1", depth: 3, move: 3, stalled: true, want: 1},
		{name: "not improving, depth 3, move 4, at a PV node", depth: 3, move: 3, stalled: true, pvNode: true, want: 1},
		{name: "not improving, depth 8, move 11", depth: 8, move: 10, stalled: true, want: 4},
		{
			name: "not improving, depth 8, move 11, at a PV node", depth: 8, move: 10, stalled: true, pvNode: true,
			want: 5,
		},
		{name: "not improving, depth 3, move 3, outside the table", depth: 3, move: 2, stalled: true, want: 2},
		{name: "not improving, depth 2, the last move", depth: 2, move: board.MaxMoves - 1, stalled: true, want: 1},
		{name: "not improving, depth 1, the last move", depth: 1, move: board.MaxMoves - 1, stalled: true, want: 0},
	}
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for i := range cases {
		c := &cases[i]
		before := s.reduced.Reduced
		got := childDepthOf(t, s, c)
		if counted := s.reduced.Reduced - before; got != c.want || counted != boolCount(c.want < c.depth-1) {
			t.Errorf("%s: child depth %d counted %d times, want depth %d", c.name, got, counted, c.want)
		}
	}
}

func boolCount(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

func TestAReducedScoutThatBeatsAlphaIsSearchedAgainEvenAtBeta(t *testing.T) {
	const alpha, beta = 10, 100
	cases := []struct {
		name          string
		score, scout  int
		reduced, want bool
	}{
		{"a reduced scout failing low", alpha, alpha + 1, true, false},
		{"a reduced scout beating alpha", alpha + 1, alpha + 1, true, true},
		{"a reduced scout reaching beta", beta, alpha + 1, true, true},
		{"a full-depth scout reaching beta", beta, alpha + 1, false, false},
		{"a full-depth scout inside the window", alpha + 1, alpha + 1, false, true},
		{"a first move searched with the node's window", alpha + 1, beta, false, false},
	}
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for _, c := range cases {
		if got := s.searchesAgain(c.score, c.scout, beta, c.reduced); got != c.want {
			t.Errorf("%s: score %d over (%d, %d) searched again %v, want %v", c.name, c.score, alpha, beta, got, c.want)
		}
	}
	s.aborted = true
	if s.searchesAgain(beta, alpha+1, beta, true) {
		t.Errorf("an interrupted reduced scout is searched again")
	}
}

func TestAZeroWindowSearchVerifiesItsReductionsWithoutWideningTheWindow(t *testing.T) {
	const depth = 6
	p := positionAfter(t, suiteFENs[0], "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.limits = Limits{Depth: depth, Nodes: NoNodeLimit}
	s.assess(&p, 0)
	s.moves(&p, depth, 0, Draw, Draw+1, false, noMove)
	if r := s.Reductions(); r.FailedHigh == 0 || s.Researches().Searched != 0 {
		t.Fatalf("a zero-window search verified %d reductions, %d failing high, and searched %d moves with a "+
			"wider window: want reductions failing high and no wider window", r.Verified, r.FailedHigh,
			s.Researches().Searched)
	}
}

func withoutReductions(s *Searcher) {
	s.reductions = new(reductionTable)
}

func TestAZeroReductionTableReducesNothing(t *testing.T) {
	const depth = 6
	for _, off := range []bool{false, true} {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		if off {
			withoutReductions(s)
		}
		p := positionAfter(t, suiteFENs[1], "")
		s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
		if reduced := s.Reductions().Reduced; (reduced == 0) != off {
			t.Fatalf("with the zero table %v, %d moves were reduced", off, reduced)
		}
	}
}

func TestAReductionVerificationIsCountedAndSoIsItsFailingHigh(t *testing.T) {
	var r Reductions
	r.record(50, 10)
	r.record(10, 10)
	r.record(-5, 10)
	if r != (Reductions{Verified: 3, FailedHigh: 1}) {
		t.Fatalf("verifications scoring 50, 10 and -5 over alpha 10 count %+v, want 3 with 1 failing high", r)
	}
}

func TestAddSumsReductions(t *testing.T) {
	sum, one := Reductions{}, Reductions{Reduced: 7, Verified: 4, FailedHigh: 1}
	sum.Add(&one)
	sum.Add(&one)
	if sum != (Reductions{Reduced: 14, Verified: 8, FailedHigh: 2}) {
		t.Fatalf("adding %+v twice gives %+v", one, sum)
	}
}

func TestAQuietMoveIsReducedWhetherOrNotItGivesCheckBecauseLMRNeverSeesTheChild(t *testing.T) {
	childDepth := reflect.TypeOf((*Searcher).childDepth)
	position := reflect.TypeFor[*board.Position]()
	for i := range childDepth.NumIn() {
		if childDepth.In(i) == position {
			t.Fatalf("childDepth takes a position as argument %d, so it could treat a check apart", i)
		}
	}
}
