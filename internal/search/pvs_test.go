package search

import (
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func withoutTableOrNullMove(s *Searcher) {
	s.tt.floor = ^record(0)
	for i := range s.frames {
		s.frames[i].afterNull = true
	}
}

func withoutPruning(s *Searcher) {
	withoutTableOrNullMove(s)
	withoutReductions(s)
	withoutReverseFutility(s)
	withoutLateMoves(s)
	withoutLosingCapturesSkipped(s)
}

func plainAlphaBetaScore(leaves *Searcher, p *board.Position, depth int) int {
	leaves.stack.Reset(p)
	return plainAlphaBeta(leaves, p, depth, 0, depth, -Infinity, Infinity)
}

func plainAlphaBeta(leaves *Searcher, p *board.Position, depth, ply, iteration, alpha, beta int) int {
	if depth == 0 {
		return leaves.quiesce(p, ply, alpha, beta)
	}
	if score, done := oracleTerminal(p, ply); done && ply > 0 {
		return score
	}
	moves := legalMoves(p)
	if len(moves) == 0 {
		return noMoveScore(p, ply)
	}
	full := depth - 1 + extensionOf(p, ply, iteration)
	best := -Infinity
	for _, m := range moves {
		u := leaves.stack.Make(p, m)
		score := -plainAlphaBeta(leaves, p, full, ply+1, iteration, -beta, -alpha)
		leaves.stack.Unmake(p, m, u)
		best, alpha = max(best, score), max(alpha, score)
		if alpha >= beta {
			break
		}
	}
	return best
}

type pvsCase struct {
	position board.Position
	deepest  int
}

func pvsCases(t *testing.T) []pvsCase {
	t.Helper()
	const fixedDeepest, randomDeepest, seed, games, plies, every = 4, 3, 11, 8, 80, 16
	var cases []pvsCase
	for _, fen := range append(append([]string(nil), oracleFENs...), suiteFENs...) {
		cases = append(cases, pvsCase{positionAfter(t, fen, ""), fixedDeepest})
	}
	positions := randomPlayoutPositions(seed, games, plies)
	for i := 0; i < len(positions); i += every {
		cases = append(cases, pvsCase{positions[i], randomDeepest})
	}
	return cases
}

type searchedLine struct {
	result     Result
	pv         []chess.Move
	reductions Reductions
	prunings   Prunings
}

func searchWith(fixture func(*Searcher), p *board.Position, depth int) searchedLine {
	var line searchedLine
	s := NewSearcher(func(info Info) { line.pv = append(line.pv[:0], info.PV...) }, time.Now, testHashMB)
	fixture(s)
	line.result = s.Search(p, &Limits{Depth: depth, Nodes: NoNodeLimit})
	line.reductions = s.Reductions()
	line.prunings = s.Prunings()
	return line
}

func TestPVSScoresMatchPlainAlphaBetaWithoutPruning(t *testing.T) {
	leaves := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for _, c := range pvsCases(t) {
		for depth := 1; depth <= c.deepest; depth++ {
			p := c.position
			got := searchWith(withoutPruning, &p, depth).result.Score
			if want := plainAlphaBetaScore(leaves, &p, depth); got != want {
				t.Fatalf("%q depth %d: PVS scores %d, plain alpha-beta %d", p.FEN(), depth, got, want)
			}
		}
	}
}

func TestTheRootSearchesOnlyTheMovesItIsGiven(t *testing.T) {
	const depth = 3
	for _, fen := range oracleFENs {
		p := positionAfter(t, fen, "")
		want := searchWith(withoutPruning, &p, depth).result
		best := -Infinity
		for _, m := range legalMoves(&p) {
			s := searcherAt(&p)
			withoutPruning(s)
			score := s.root(&p, []chess.Move{m}, depth, -Infinity, Infinity)
			if line := s.pv.line(); len(line) == 0 || line[0] != m {
				t.Fatalf("%q: the root, given only %v, finds the line %v", fen, m, line)
			}
			best = max(best, score)
		}
		if best != want.Score {
			t.Errorf("%q: the best move alone scores %d, and the whole list scores %d", fen, best, want.Score)
		}
	}
}

func leafValue(t *testing.T, leaves *Searcher, p *board.Position, depth int, pv []chess.Move) (int, bool) {
	t.Helper()
	left := depthLeftAfter(t, p, depth, pv)
	sign := 1 - 2*(len(pv)%2)
	ply := len(pv)
	if score, done := oracleTerminal(p, ply); done {
		return sign * score, true
	}
	if moves := legalMoves(p); len(moves) == 0 {
		return sign * noMoveScore(p, ply), true
	}
	leaves.stack.Reset(p)
	return sign * leaves.quiesce(p, ply, -Infinity, Infinity), left == 0
}

func principalVariationsAreWorthTheScoreAndReachTheDepth(
	t *testing.T, fixture func(*Searcher), cases []pvsCase,
) (Reductions, Prunings) {
	t.Helper()
	leaves := NewSearcher(ignoreInfo, time.Now, testHashMB)
	var reductions Reductions
	var prunings Prunings
	for i := range cases {
		c := &cases[i]
		for depth := 1; depth <= c.deepest; depth++ {
			p := c.position
			line := searchWith(fixture, &p, depth)
			reductions.Add(&line.reductions)
			prunings.Add(&line.prunings)
			value, ended := leafValue(t, leaves, &p, depth, line.pv)
			if len(line.pv) == 0 || line.pv[0] != line.result.Best || value != line.result.Score || !ended {
				t.Fatalf("%q depth %d: PV %v for best %v scoring %d leads to %d, ended %v",
					c.position.FEN(), depth, line.pv, line.result.Best, line.result.Score, value, ended)
			}
		}
	}
	return reductions, prunings
}

func TestPrincipalVariationIsWorthTheScoreAndReachesTheDepthWithoutPruning(t *testing.T) {
	principalVariationsAreWorthTheScoreAndReachTheDepth(t, withoutPruning, pvsCases(t))
}

func TestPrincipalVariationIsWorthTheScoreAndReachesTheDepthWithReductionsAndForwardPruning(t *testing.T) {
	const deepest = 6
	var cases []pvsCase
	for _, fen := range suiteFENs {
		cases = append(cases, pvsCase{positionAfter(t, fen, ""), deepest})
	}
	reductions, prunings := principalVariationsAreWorthTheScoreAndReachTheDepth(t, withoutTableOrNullMove, cases)
	if reductions.FailedHigh == 0 || reductions.FailedHigh == reductions.Verified {
		t.Fatalf("reductions %+v: the test needs verifications both failing high and failing low", reductions)
	}
	for name, counts := range map[string]*[MaxPly + 1]uint64{
		"nodes by reverse futility": &prunings.ReverseFutility, "late moves": &prunings.LateMoves,
		"losing captures": &prunings.LosingCaptures,
	} {
		if sumByDepth(counts) == 0 {
			t.Errorf("no %s were pruned: the test needs every pruning", name)
		}
	}
}

const perpetualFEN = "5r1k/8/6Q1/8/8/3K4/1p6/q7 w - - 0 1"

type lineEnd int

const (
	endsAtTheDepth lineEnd = iota
	endsAtATerminalNode
	endsAtATableEntry
	endsUnexplained
)

func howTheLineEnds(t *testing.T, s *Searcher, p *board.Position, depth int, pv []chess.Move) lineEnd {
	t.Helper()
	left := depthLeftAfter(t, p, depth, pv)
	if left == 0 {
		return endsAtTheDepth
	}
	if _, done := oracleTerminal(p, len(pv)); done || len(legalMoves(p)) == 0 {
		return endsAtATerminalNode
	}
	if s.tt.probe(p.Key()).depth() >= left {
		return endsAtATableEntry
	}
	return endsUnexplained
}

func TestPrincipalVariationIsLegalAndEndsEarlyOnlyAtATableEntryOrATerminalNode(t *testing.T) {
	const shallowest, deepest = 4, 7
	cases := append(pvsCases(t), pvsCase{position: positionAfter(t, perpetualFEN, "")})
	var ends [endsUnexplained + 1]int
	for _, c := range cases {
		for depth := shallowest; depth <= deepest; depth++ {
			s := NewSearcher(ignoreInfo, time.Now, DefaultHashMB)
			p := c.position
			got := s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
			pv := slices.Clone(s.pv.line())
			end := howTheLineEnds(t, s, &p, depth, pv)
			if len(pv) == 0 || pv[0] != got.Best || end == endsUnexplained {
				t.Fatalf("%q depth %d: PV %v for best %v ends early with no table entry or terminal node behind it",
					c.position.FEN(), depth, pv, got.Best)
			}
			ends[end]++
		}
	}
	if ends[endsAtATableEntry] == 0 || ends[endsAtATerminalNode] == 0 {
		t.Fatalf("the lines end %v times at the depth, a terminal node and a table entry: "+
			"the test needs each early end", ends[:endsUnexplained])
	}
}

const quietLeavesFEN = "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1"

func pvsNodes(scores []int, alpha, beta int) (int, int) {
	nodes, again := 0, 0
	for i, score := range scores {
		nodes++
		if i > 0 && score > alpha && score < beta {
			again++
		}
		alpha = max(alpha, score)
		if alpha >= beta {
			break
		}
	}
	return nodes + again, again
}

func TestOnlyALaterMoveInsideAWideWindowIsSearchedAgain(t *testing.T) {
	p := positionAfter(t, quietLeavesFEN, "")
	moves := legalMoves(&p)
	scores := make([]int, len(moves))
	for i, m := range moves {
		scores[i] = depthOneScore(t, &p, m.String())
	}
	first, best := scores[0], slices.Max(scores)
	windows := []struct {
		name        string
		alpha, beta int
	}{
		{"the full window", -Infinity, Infinity},
		{"a window the best move reaches", first - 1, best},
		{"a zero window", best, best + 1},
	}
	for _, w := range windows {
		s := searcherAt(&p)
		withoutLateMoves(s)
		s.moves(&p, 1, 0, w.alpha, w.beta, false, noMove)
		nodes, again := pvsNodes(scores, w.alpha, w.beta)
		if s.nodes != uint64(nodes) || s.Researches().Searched != uint64(again) {
			t.Fatalf("%s (%d, %d) over leaves scoring %v: %d nodes and %d second searches, want %d and %d",
				w.name, w.alpha, w.beta, scores, s.nodes, s.Researches().Searched, nodes, again)
		}
	}
	if _, again := pvsNodes(scores, -Infinity, Infinity); again == 0 {
		t.Fatalf("leaves scoring %v need no second search: the test needs a later best move", scores)
	}
}

func TestAnInterruptedZeroWindowSearchIsNotSearchedAgain(t *testing.T) {
	p := positionAfter(t, "4k3/4p3/8/8/8/8/8/4K3 w - - 0 1", "")
	if first := depthOneScore(t, &p, legalMoves(&p)[0].String()); first >= Draw {
		t.Fatalf("the first move scores %d: the test needs the abort's draw to land inside the window", first)
	}
	s := searcherAt(&p)
	s.limits, s.polling = Limits{Depth: 1, Nodes: 2}, true
	if score := s.moves(&p, 1, 0, -Infinity, Infinity, false, noMove); score != Draw || s.nodes != 2 {
		t.Fatalf("a search stopped at the second move scores %d after %d nodes, want a draw after exactly 2",
			score, s.nodes)
	}
}

func TestAMateFoundByALaterRootMoveIsExactThroughTheSecondSearch(t *testing.T) {
	const fen, mateIn = "3k4/8/4K3/8/1p6/1P6/8/7R w - - 0 1", 2
	found := 2*mateIn - 1
	var reports []depthReport
	s := newReportingSearcher(&reports)
	p := positionAfter(t, fen, "")
	got := s.Search(&p, &Limits{Depth: found, Nodes: NoNodeLimit})
	if reports[found-2].best == got.Best.String() {
		t.Fatalf("depth %d already played %v: the test needs the mate found by a later root move", found-1, got.Best)
	}
	if got.Score != Mate-found || !s.provenMate(&p, got.Score) || s.Researches().Searched == 0 {
		t.Fatalf("depth %d scores %d with %v after %d second searches, want mate in %d with a mating PV",
			found, got.Score, got.Best, s.Researches().Searched, mateIn)
	}
}
