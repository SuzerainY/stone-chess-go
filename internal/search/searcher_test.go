package search

import (
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func TestSearchTakesAHangingQueen(t *testing.T) {
	if got := searchTo(t, "4k3/8/8/3q4/8/8/8/3RK3 w - - 0 1", "", 1); got.Best.String() != "d1d5" {
		t.Fatalf("best move %v, want d1d5", got.Best)
	}
}

func TestQuiescenceSeesThePawnRecaptureAtDepthOne(t *testing.T) {
	if got := searchTo(t, "4k3/8/4p3/3p4/8/8/8/3QK3 w - - 0 1", "", 1); got.Best.String() == "d1d5" {
		t.Fatal("at depth 1 the queen still takes the defended pawn")
	}
}

func TestSearchFindsMateInOneFromDepthOne(t *testing.T) {
	const deepest = 5
	for depth := 1; depth <= deepest; depth++ {
		got := searchTo(t, "6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1", "", depth)
		if got.Best.String() != "a1a8" || got.Score != Mate-1 {
			t.Fatalf("depth %d: best %v scoring %d, want a1a8 scoring %d", depth, got.Best, got.Score, Mate-1)
		}
	}
	if moves, mate := MateIn(Mate - 1); moves != 1 || !mate {
		t.Fatalf("MateIn = %d, %v, want 1, true", moves, mate)
	}
}

func TestSearchScoresBeingMatedInOneFromDepthTwo(t *testing.T) {
	got := searchTo(t, "k7/8/1K6/8/8/8/8/7R b - - 0 1", "", 2)
	if got.Best.String() != "a8b8" || got.Score != -Mate+2 {
		t.Fatalf("best %v scoring %d, want a8b8 scoring %d", got.Best, got.Score, -Mate+2)
	}
}

func TestRootWithoutLegalMovesHasNoBestMove(t *testing.T) {
	tests := []struct {
		name, fen string
		score     int
	}{
		{"checkmated", "k6R/8/1K6/8/8/8/8/8 b - - 0 1", -Mate},
		{"stalemated", "k7/8/1Q6/8/8/8/8/K7 b - - 0 1", Draw},
	}
	for _, tt := range tests {
		if got := searchTo(t, tt.fen, "", 3); got.Best != 0 || got.Score != tt.score {
			t.Fatalf("%s: best %v scoring %d, want no move scoring %d", tt.name, got.Best, got.Score, tt.score)
		}
	}
}

func TestSearchTakesAThreefoldRepetitionWhenLosing(t *testing.T) {
	got := searchTo(t, "4k3/8/8/8/8/8/8/3QK3 w - - 0 1", "d1d2 e8f8 d2d1 f8e8 d1d2 e8f8 d2d1", 1)
	if got.Best.String() != "f8e8" || got.Score != Draw {
		t.Fatalf("best %v scoring %d, want the repeating f8e8 scoring %d", got.Best, got.Score, Draw)
	}
}

func TestRootAtTheFiftyMoveLimitIsSearchedAndScoresADraw(t *testing.T) {
	got := searchTo(t, "4k3/8/8/8/8/8/8/R3K3 w - - 100 80", "", 2)
	if got.Best == 0 || got.Depth != 2 || got.Score != Draw {
		t.Fatalf("best %v at depth %d scoring %d, want a move at depth 2 scoring %d",
			got.Best, got.Depth, got.Score, Draw)
	}
}

func TestSearchReportsEachCompletedDepthInOrder(t *testing.T) {
	var depths []int
	s := NewSearcher(func(info Info) { depths = append(depths, info.Depth) }, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	got := s.Search(&p, &Limits{Depth: 4, Nodes: NoNodeLimit})
	if len(depths) != 4 || depths[0] != 1 || depths[3] != 4 || got.Depth != 4 {
		t.Fatalf("reported depths %v and result depth %d, want 1 to 4", depths, got.Depth)
	}
}

func TestPrincipalVariationIsLegalAndStartsWithTheBestMove(t *testing.T) {
	for _, fen := range suiteFENs {
		var line []chess.Move
		s := NewSearcher(func(info Info) { line = append(line[:0], info.PV...) }, time.Now, testHashMB)
		p := positionAfter(t, fen, "")
		got := s.Search(&p, &Limits{Depth: 4, Nodes: NoNodeLimit})
		replay := positionAfter(t, fen, "")
		if left := depthLeftAfter(t, &replay, got.Depth, line); len(line) == 0 || left < 0 || line[0] != got.Best {
			t.Fatalf("%q: PV %v for best %v at depth %d leaves %d plies", fen, line, got.Best, got.Depth, left)
		}
	}
}

func TestSearchIsDeterministicAndLeavesThePositionUnchanged(t *testing.T) {
	for _, fen := range suiteFENs {
		p := positionAfter(t, fen, "")
		before := p
		first := NewSearcher(ignoreInfo, time.Now, testHashMB).Search(&p, &Limits{Depth: 4, Nodes: NoNodeLimit})
		second := NewSearcher(ignoreInfo, time.Now, testHashMB).Search(&p, &Limits{Depth: 4, Nodes: NoNodeLimit})
		if first != second {
			t.Fatalf("%q: two searches give %+v and %+v", fen, first, second)
		}
		if p != before {
			t.Fatalf("%q: the search changed the position", fen)
		}
	}
}

func TestDepthOneCompletesWhateverTheNodeLimit(t *testing.T) {
	p := positionAfter(t, suiteFENs[1], "")
	got := NewSearcher(ignoreInfo, time.Now, testHashMB).Search(&p, &Limits{Depth: 5, Nodes: 1})
	if got.Depth != 1 || got.Best == 0 {
		t.Fatalf("a one-node limit gives depth %d and best %v, want depth 1 with a move", got.Depth, got.Best)
	}
}

func TestNodeLimitIsExactFromDepthTwo(t *testing.T) {
	const limit = 5000
	p := positionAfter(t, suiteFENs[1], "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	if got := s.Search(&p, &Limits{Depth: MaxPly, Nodes: limit}); got.Nodes != limit {
		t.Fatalf("searched %d nodes, want exactly %d", got.Nodes, limit)
	}
}

func TestEveryNodeLimitFromDepthTwoIsExact(t *testing.T) {
	const widest = 2500
	depthOne := nodesPerDepth(t, suiteFENs[1], 1)[0]
	p := positionAfter(t, suiteFENs[1], "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for limit := depthOne + 1; limit <= widest; limit++ {
		s.NewGame()
		if got := s.Search(&p, &Limits{Depth: MaxPly, Nodes: limit}); got.Nodes != limit {
			t.Fatalf("a limit of %d nodes searched %d: every interrupted search, re-searches included, "+
				"must stop at the limit", limit, got.Nodes)
		}
	}
}

func firstPollAfter(depthOne uint64) uint64 {
	return depthOne | pollMask + 1
}

func lastDepthBefore(nodes []uint64, limit uint64) int {
	depth := 1
	for i, n := range nodes[1:] {
		if n < limit {
			depth = i + 2
		}
	}
	return depth
}

func TestStopEndsSearchesAtTheFirstPollUntilCleared(t *testing.T) {
	const deepest = 5
	nodes := nodesPerDepth(t, suiteFENs[1], deepest)
	firstPoll := firstPollAfter(nodes[0])
	if nodes[deepest-1] <= firstPoll {
		t.Fatalf("depth %d ends at %d nodes, before the first poll at %d: the test needs a larger tree",
			deepest, nodes[deepest-1], firstPoll)
	}
	want := lastDepthBefore(nodes, firstPoll)
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	s.Stop()
	for search := range 2 {
		s.NewGame()
		got := s.Search(&p, &Limits{Depth: deepest, Nodes: NoNodeLimit})
		if got.Depth != want || got.Best == 0 || got.Nodes != firstPoll {
			t.Fatalf("stopped search %d gives depth %d, best %v after %d nodes, want depth %d at node %d: "+
				"the stop request must stay until ClearStop", search+1, got.Depth, got.Best, got.Nodes, want, firstPoll)
		}
	}
	s.ClearStop()
	s.NewGame()
	if got := s.Search(&p, &Limits{Depth: deepest, Nodes: NoNodeLimit}); got.Depth != deepest {
		t.Fatalf("after ClearStop the search reaches depth %d, want %d", got.Depth, deepest)
	}
}

const runawayNodes = 20_000_000

func TestStopDuringASearchKeepsTheLastCompletedDepth(t *testing.T) {
	var s *Searcher
	s = NewSearcher(func(info Info) {
		if info.Depth == 2 {
			s.Stop()
		}
	}, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	if got := s.Search(&p, &Limits{Depth: MaxPly, Nodes: runawayNodes}); got.Depth != 2 {
		t.Fatalf("stopped after depth 2, the result is depth %d", got.Depth)
	}
}

func TestStopFromAnotherGoroutineEndsTheSearchBeforeItsLimits(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	done := make(chan Result)
	go func() { done <- s.Search(&p, &Limits{Depth: MaxPly, Nodes: runawayNodes}) }()
	time.Sleep(50 * time.Millisecond)
	s.Stop()
	got := <-done
	if got.Best == 0 || got.Nodes >= runawayNodes {
		t.Fatalf("the stopped search gives best %v after %d nodes, want a move before node %d",
			got.Best, got.Nodes, runawayNodes)
	}
}

func TestSearchAndNewGameAllocateNothing(t *testing.T) {
	const depth = firstWindowedDepth
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	controls := []TimeControl{
		{Mode: Untimed},
		{Mode: Clock, Left: time.Hour},
		{Mode: Increment, Left: time.Hour, Increment: time.Second},
		{Mode: MoveTime, MoveTime: time.Hour},
	}
	for _, fen := range []string{suiteFENs[1], perpetualFEN, "3k4/8/4K3/8/8/8/8/7R w - - 0 1"} {
		p := positionAfter(t, fen, "")
		for _, tc := range controls {
			tc.Start = time.Now()
			limits := Limits{Depth: depth, Nodes: NoNodeLimit, Time: tc}
			if allocs := testing.AllocsPerRun(5, func() { s.NewGame(); s.Search(&p, &limits) }); allocs != 0 {
				t.Fatalf("%q: a new game and a depth-%d search with time control %+v allocate %v times",
					fen, depth, tc, allocs)
			}
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	const depth = 4
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	positions := make([]board.Position, len(suiteFENs))
	for i, fen := range suiteFENs {
		positions[i] = positionAfter(b, fen, "")
	}
	var nodes uint64
	for b.Loop() {
		for i := range positions {
			nodes += s.Search(&positions[i], &Limits{Depth: depth, Nodes: NoNodeLimit}).Nodes
		}
	}
	b.ReportMetric(float64(nodes)/b.Elapsed().Seconds(), "nodes/s")
}

func TestPerpetualCheckScoresADrawOnceTheRepetitionIsInTheTree(t *testing.T) {
	const fen = "5r1k/8/6Q1/8/8/3K4/1p6/q7 w - - 0 1"
	if got := searchTo(t, fen, "", 2); got.Score >= Draw {
		t.Fatalf("at depth 2, before the repetition is visible, White scores %d, want below a draw", got.Score)
	}
	for _, depth := range []int{3, 4} {
		if got := searchTo(t, fen, "", depth); got.Best.String() != "g6h6" || got.Score != Draw {
			t.Fatalf("at depth %d the best move is %v scoring %d, want the checking g6h6 scoring a draw",
				depth, got.Best, got.Score)
		}
	}
}

func TestRepeatingAPositionOnceIsNotADraw(t *testing.T) {
	for _, depth := range []int{1, 2} {
		got := searchTo(t, "4k3/8/8/8/8/8/8/3QK3 w - - 0 1", "d1d2 e8f8 d2d1", depth)
		if got.Best.String() == "f8e8" || got.Score >= Draw {
			t.Fatalf("depth %d: best %v scoring %d, want a losing move other than the twofold f8e8",
				depth, got.Best, got.Score)
		}
	}
}

func TestWinningSideAvoidsTheThreefoldRepetition(t *testing.T) {
	const fen = "4k3/8/8/3Q4/8/8/8/4K3 b - - 0 1"
	if got := searchTo(t, fen, "e8f8 d5d2 f8e8", 1); got.Best.String() != "d2d5" {
		t.Fatalf("before any repetition the best move is %v, want d2d5", got.Best)
	}
	got := searchTo(t, fen, "e8f8 d5d2 f8e8 d2d5 e8f8 d5d2 f8e8", 1)
	if got.Best.String() == "d2d5" || got.Score <= Draw {
		t.Fatalf("best %v scoring %d, want a winning move other than the threefold d2d5", got.Best, got.Score)
	}
}

func TestSearchAvoidsAllowingMateInOneFromDepthTwo(t *testing.T) {
	const fen = "1r4k1/5ppp/8/8/8/8/1N3PPP/4R1K1 b - - 0 1"
	if got := searchTo(t, fen, "", 1); got.Best.String() != "b8b2" {
		t.Fatalf("at depth 1 the best move is %v, want the greedy b8b2", got.Best)
	}
	if got := searchTo(t, fen, "", 2); got.Best.String() == "b8b2" {
		t.Fatal("at depth 2 the rook still takes b2 and allows e1e8 mate")
	}
}

func TestPawnMoveOnTheHundredthPlyResetsTheFiftyMoveClock(t *testing.T) {
	got := searchTo(t, "4k3/8/8/8/8/8/4P3/R3K3 w - - 99 80", "", 1)
	if best := got.Best.String(); best != "e2e3" && best != "e2e4" || got.Score <= Draw {
		t.Fatalf("best %v scoring %d, want a winning pawn move", got.Best, got.Score)
	}
}

func TestMateOnTheHundredthPlyBeatsTheFiftyMoveRule(t *testing.T) {
	got := searchTo(t, "6k1/5ppp/8/8/8/8/8/R5K1 w - - 99 80", "", 1)
	if got.Best.String() != "a1a8" || got.Score != Mate-1 {
		t.Fatalf("best %v scoring %d, want a1a8 scoring %d", got.Best, got.Score, Mate-1)
	}
}

func TestSearchAvoidsStalematingWhenWinningFromDepthTwo(t *testing.T) {
	const fen = "7k/7p/7P/6r1/8/8/2K5/6Q1 w - - 0 1"
	if got := searchTo(t, fen, "", 1); got.Best.String() != "g1g5" {
		t.Fatalf("at depth 1 the best move is %v, want the greedy, stalemating g1g5", got.Best)
	}
	if got := searchTo(t, fen, "", 2); got.Best.String() == "g1g5" || got.Score <= Draw {
		t.Fatalf("at depth 2 the best move is %v scoring %d, want a winning move other than g1g5", got.Best, got.Score)
	}
}

func TestDepthOneStaysWithinItsNodeBound(t *testing.T) {
	tests := []struct {
		name, fen string
		bound     uint64
	}{
		{"ten queens in a melee", "1q1q1q2/1k6/8/2QqQq2/2qQqQ2/8/1K6/1Q1Q1Q2 w - - 0 1", 500_000},
		{"kiwipete", suiteFENs[1], 5_000},
	}
	for _, tt := range tests {
		if got := searchTo(t, tt.fen, "", 1); got.Depth != 1 || got.Nodes > tt.bound {
			t.Fatalf("%s: depth 1 searched %d nodes, want at most %d", tt.name, got.Nodes, tt.bound)
		}
	}
}

const nodeTime = time.Microsecond

var clockBase = time.Unix(0, 0)

func searchOnNodeClock(t *testing.T, fen string, limits *Limits) Result {
	t.Helper()
	return searchOnClock(t, fen, nodeTime, limits)
}

func searchOnClock(t *testing.T, fen string, perNode time.Duration, limits *Limits) Result {
	t.Helper()
	p := positionAfter(t, fen, "")
	return searcherOnClock(perNode).Search(&p, limits)
}

func searcherOnClock(perNode time.Duration) *Searcher {
	var s *Searcher
	nodeClock := func() time.Time { return clockBase.Add(time.Duration(s.nodes) * perNode) }
	s = NewSearcher(ignoreInfo, nodeClock, testHashMB)
	return s
}

func moveTimeLimits(moveTime time.Duration, start time.Time) *Limits {
	timeControl := TimeControl{Mode: MoveTime, MoveTime: moveTime, Start: start}
	return &Limits{Depth: MaxPly, Nodes: runawayNodes, Time: timeControl}
}

func nodesPerDepth(t *testing.T, fen string, depth int) []uint64 {
	t.Helper()
	var nodes []uint64
	s := NewSearcher(func(info Info) { nodes = append(nodes, info.Nodes) }, time.Now, testHashMB)
	p := positionAfter(t, fen, "")
	s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
	return nodes
}

func searchWithNodeLimits(t *testing.T, fen string, soft, hard uint64) Result {
	t.Helper()
	p := positionAfter(t, fen, "")
	limits := Limits{Depth: MaxPly, Nodes: hard, SoftNodes: soft}
	return NewSearcher(ignoreInfo, time.Now, testHashMB).Search(&p, &limits)
}

func TestNoNewDepthStartsOnceTheSoftNodeLimitIsReached(t *testing.T) {
	const deepest = 5
	nodes := nodesPerDepth(t, suiteFENs[1], deepest)
	for depth := 1; depth < deepest; depth++ {
		reached := nodes[depth-1]
		if got := searchWithNodeLimits(t, suiteFENs[1], reached, NoNodeLimit); got.Depth != depth ||
			got.Nodes != reached {
			t.Errorf("a soft limit of %d nodes ends at depth %d after %d nodes, want depth %d", reached,
				got.Depth, got.Nodes, depth)
		}
		if got := searchWithNodeLimits(t, suiteFENs[1], reached+1, NoNodeLimit); got.Depth != depth+1 ||
			got.Nodes != nodes[depth] {
			t.Errorf("a soft limit of %d nodes ends at depth %d after %d nodes, want depth %d completed at %d",
				reached+1, got.Depth, got.Nodes, depth+1, nodes[depth])
		}
	}
}

func TestTheHardNodeLimitStillInterruptsADepthBelowTheSoftLimit(t *testing.T) {
	nodes := nodesPerDepth(t, suiteFENs[1], 4)
	hard := (nodes[2] + nodes[3]) / 2
	if got := searchWithNodeLimits(t, suiteFENs[1], nodes[3], hard); got.Depth != 3 || got.Nodes != hard {
		t.Fatalf("depth %d after %d nodes, want depth 3 kept and the search stopped at the hard limit, %d",
			got.Depth, got.Nodes, hard)
	}
}

func TestOnlyASearchCutShortByALimitIsInterrupted(t *testing.T) {
	nodes := nodesPerDepth(t, suiteFENs[1], 4)
	tests := []struct {
		name        string
		soft, hard  uint64
		interrupted bool
	}{
		{"no limit", 0, NoNodeLimit, false},
		{"a soft limit", nodes[1], NoNodeLimit, false},
		{"a hard limit inside depth 4", 0, (nodes[2] + nodes[3]) / 2, true},
	}
	for _, tt := range tests {
		p := positionAfter(t, suiteFENs[1], "")
		limits := Limits{Depth: 4, Nodes: tt.hard, SoftNodes: tt.soft}
		if got := NewSearcher(ignoreInfo, time.Now, testHashMB).Search(&p, &limits); got.Interrupted != tt.interrupted {
			t.Errorf("%s: interrupted %v, want %v", tt.name, got.Interrupted, tt.interrupted)
		}
	}
}

func TestASoftNodeLimitOfZeroLimitsNothing(t *testing.T) {
	if got := (&Limits{}).softNodes(); got != NoNodeLimit {
		t.Fatalf("no soft node limit gives %d, want NoNodeLimit", got)
	}
	if got := (&Limits{SoftNodes: 7}).softNodes(); got != 7 {
		t.Fatalf("a soft node limit of 7 gives %d", got)
	}
}

func TestNoNewDepthStartsOnceHalfTheSoftLimitHasPassed(t *testing.T) {
	afterTwo := nodesPerDepth(t, suiteFENs[1], 2)[1]
	got := searchOnNodeClock(t, suiteFENs[1], moveTimeLimits(2*time.Duration(afterTwo)*nodeTime, clockBase))
	if got.Depth != 2 || got.Nodes != afterTwo {
		t.Fatalf("depth %d after %d nodes, want to stop after depth 2 at %d nodes", got.Depth, got.Nodes, afterTwo)
	}
}

func TestHardLimitInterruptsADepthAtItsFirstPoll(t *testing.T) {
	const kept = 6
	nodes := nodesPerDepth(t, suiteFENs[1], kept+1)
	hard := 2 * (nodes[kept-1] + 1)
	if nodes[kept] <= hard {
		t.Fatalf("depth %d ends at %d nodes, before the hard limit at %d: the test needs a larger tree",
			kept+1, nodes[kept], hard)
	}
	got := searchOnNodeClock(t, suiteFENs[1], moveTimeLimits(time.Duration(hard)*nodeTime, clockBase))
	if firstPoll := (hard + pollMask) &^ pollMask; got.Depth != kept || got.Nodes != firstPoll {
		t.Fatalf("depth %d after %d nodes, want depth %d kept and the next stopped at node %d",
			got.Depth, got.Nodes, kept, firstPoll)
	}
}

func TestDepthOneCompletesWhateverTheTimeLimit(t *testing.T) {
	const slowNode = time.Millisecond
	depthOne := nodesPerDepth(t, suiteFENs[1], 1)[0]
	got := searchOnClock(t, suiteFENs[1], slowNode, moveTimeLimits(slowNode, clockBase))
	if got.Depth != 1 || got.Best == 0 || got.Nodes != depthOne {
		t.Fatalf("depth %d with %v after %d nodes, want depth 1 complete at %d nodes",
			got.Depth, got.Best, got.Nodes, depthOne)
	}
}

func TestElapsedTimeCountsFromTheStartOfGo(t *testing.T) {
	got := searchOnNodeClock(t, suiteFENs[1], moveTimeLimits(time.Second, clockBase.Add(-time.Second)))
	if got.Depth != 1 {
		t.Fatalf("a search whose movetime passed before it started reached depth %d, want 1", got.Depth)
	}
}

func TestTimedSearchesMoveAtOnceWhenTheMoveIsDecided(t *testing.T) {
	tests := []struct {
		name, fen string
		decided   int
	}{
		{"one legal move", "7k/8/8/8/8/6N1/5PPP/r5K1 w - - 0 1", 1},
		{"a mate in one, which nothing can be shorter than", "6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1", 1},
		{"a mate in two, once no shorter mate can hide", "3k4/8/4K3/8/8/8/8/7R w - - 0 1", mateExactDepth(2)},
	}
	untimedDepth := mateExactDepth(2) + 1
	for _, tt := range tests {
		timed := searchOnNodeClock(t, tt.fen, moveTimeLimits(time.Hour, clockBase))
		untimed := searchTo(t, tt.fen, "", untimedDepth)
		if timed.Depth != tt.decided || untimed.Depth != untimedDepth {
			t.Fatalf("%s: timed search stops at depth %d and untimed at %d, want %d and %d",
				tt.name, timed.Depth, untimed.Depth, tt.decided, untimedDepth)
		}
	}
}

func TestBeingMatedDoesNotEndATimedSearch(t *testing.T) {
	const depth = 6
	limits := moveTimeLimits(time.Hour, clockBase)
	limits.Depth = depth
	got := searchOnNodeClock(t, "5rk1/5p1p/5PpQ/8/8/8/6PP/6K1 b - - 0 1", limits)
	if moves, mate := MateIn(got.Score); got.Depth != depth || !mate || moves >= 0 {
		t.Fatalf("depth %d scoring %d, want depth %d scoring a mate against the side to move",
			got.Depth, got.Score, depth)
	}
}

func TestAMateScoreWithoutAMatingPVDoesNotEndATimedSearch(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, "3k4/8/4K3/8/8/8/8/7R w - - 0 1", "")
	s.Search(&p, &Limits{Depth: 3, Nodes: NoNodeLimit})
	if !s.provenMate(&p, Mate-3) {
		t.Fatal("the mate in 2 is not proven by its PV")
	}
	for _, score := range []int{Mate - 1, Mate - 5, MateBound - 1, -Mate + 2} {
		if s.provenMate(&p, score) {
			t.Errorf("a PV mating in 3 plies proves the score %d", score)
		}
	}
	before := p
	for i, text := range []string{"h1h2", "d8c8", "h2h3"} {
		s.pv.moves[0][i] = legalMove(t, &p, text)
		p.Make(s.pv.moves[0][i])
	}
	p = before
	if s.provenMate(&p, Mate-3) || p != before {
		t.Fatal("a three-ply PV that does not mate proves the mate, or the check changed the position")
	}
}

func TestUntimedSearchesNeverReadTheClock(t *testing.T) {
	reads := 0
	s := NewSearcher(ignoreInfo, func() time.Time { reads++; return clockBase }, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	s.Search(&p, &Limits{Depth: 3, Nodes: NoNodeLimit})
	if reads != 0 {
		t.Fatalf("an untimed search read the clock %d times", reads)
	}
}

func TestSearchDepthStopsAtMaxPly(t *testing.T) {
	if got := searchTo(t, "k7/8/8/8/8/8/8/K7 w - - 0 1", "", MaxPly+10); got.Depth != MaxPly {
		t.Fatalf("searched to depth %d, want at most %d", got.Depth, MaxPly)
	}
}

func TestTheRootEntryIsTheLastCompletedDepthsWhereverTheSearchIsInterrupted(t *testing.T) {
	const firstLimit, lastLimit, step = 2_000, 400_000, 3
	for _, fen := range suiteFENs[:4] {
		p := positionAfter(t, fen, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		for limit := uint64(firstLimit); limit <= lastLimit; limit *= step {
			s.NewGame()
			got := s.Search(&p, &Limits{Depth: MaxPly, Nodes: limit})
			if root := s.tt.probe(p.Key()); !keepsTheCompletedDepth(root, got) {
				t.Errorf("%s, %d nodes: root entry depth %d, bound %d, move %v after the result %+v",
					fen, limit, root.depth(), root.bound(), root.move(), got)
			}
		}
	}
}

func keepsTheCompletedDepth(root record, got Result) bool {
	if root.bound() == exactBound {
		return root.depth() == got.Depth && root.move() == got.Best
	}
	return root.depth() == got.Depth+1
}
