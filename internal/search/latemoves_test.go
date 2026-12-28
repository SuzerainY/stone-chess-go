package search

import (
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestLateMoveCountsAreThreePlusTheDepthSquaredHalvedWhenNotImprovingUpToDepthFour(t *testing.T) {
	want := [improvements]map[int]int{
		notImproving: {1: 2, 2: 3, 3: 6, 4: 9},
		improving:    {1: 4, 2: 7, 3: 12, 4: 19},
	}
	for trend, counts := range lateMovesByDepth {
		for depth, count := range counts {
			limit, limited := want[trend][depth]
			if limited && count != limit || !limited && count != neverLate {
				t.Errorf("improvement %d: at depth %d a quiet move is late after %d", trend, depth, count)
			}
		}
	}
}

const (
	unreachable     = 5000
	manyMovesFEN    = "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"
	rookChecksFEN   = "4k3/8/8/8/8/8/P1PPPP2/R2QKBNR w - - 0 1"
	promotesFEN     = "8/1P4k1/8/8/8/8/P1PPPP2/R1BQKBNR w - - 0 1"
	backRankFEN     = "r5k1/8/8/8/8/8/1PPPPPPP/6K1 w - - 0 1"
	backRankMateFEN = "6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1"
)

func checksWhenMade(p *board.Position, m chess.Move) bool {
	u := p.Make(m)
	defer p.Unmake(m, u)
	return p.InCheck()
}

func searchedWithin(p *board.Position, order *moveOrder, depth int) []chess.Move {
	var searched []chess.Move
	quiets := 0
	for i := range order.count {
		m := order.next(i)
		late := isQuiet(p, m) && quiets >= lateMovesByDepth[improving][depth]
		losing := i > 0 && p.IsCapture(m) && !see(p, m, losingCaptureFloors[depth])
		if !late && !losing || checksWhenMade(p, m) {
			searched = append(searched, m)
			quiets += quietCount(p, m)
		}
	}
	return searched
}

func searchedMoves(order *moveOrder) []chess.Move {
	moves := make([]chess.Move, order.count)
	for i := range moves {
		moves[i] = order.searched(i)
	}
	return moves
}

type lateMoveCase struct {
	fen       string
	depth     int
	quietHead bool
}

func lateMoveCases() []lateMoveCase {
	var cases []lateMoveCase
	for _, fen := range []string{manyMovesFEN, rookChecksFEN, promotesFEN} {
		for depth := 1; depth <= lateMoveMaxDepth; depth++ {
			cases = append(cases, lateMoveCase{fen, depth, false}, lateMoveCase{fen, depth, true})
		}
	}
	return cases
}

func TestAFailingNodeSkipsExactlyItsLateQuietMovesAndLosingCapturesThatGiveNoCheck(t *testing.T) {
	for _, c := range lateMoveCases() {
		p := positionAfter(t, c.fen, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		tableMove := noMove
		if c.quietHead {
			quiets := quietMoves(&p)
			tableMove, s.frameAt(0).killers = quiets[0], killerPair{quiets[2], quiets[4]}
		}
		var order moveOrder
		quiet := s.quietScorerAt(&p, 0)
		order.fill(&p, legalMoves(&p), noMove, tableMove, &quiet)
		keyLosingCapturesLast(&p, &order)
		legal := order.count
		want := searchedWithin(&p, &order, c.depth)
		s.assess(&p, 0)
		s.moves(&p, c.depth, 0, unreachable, unreachable+1, false, tableMove)
		got, prunings := searchedMoves(&s.frameAt(0).order), s.Prunings()
		late, losing := prunings.LateMoves[c.depth], prunings.LosingCaptures[c.depth]
		if !slices.Equal(got, want) || late+losing != uint64(legal-len(want)) || late == 0 {
			t.Errorf("%+v: searched %v and counted %d late and %d losing moves skipped, want %v searched of %d",
				c, got, late, losing, want, legal)
		}
	}
}

func TestLateMovePruningNeverSkipsALosingCapture(t *testing.T) {
	const fen, depth = "6k1/5p2/4p3/8/3N4/8/8/Q5K1 w - - 0 1", 3
	p := positionAfter(t, fen, "")
	capture := legalMove(t, &p, "d4e6")
	if see(&p, capture, 0) || !see(&p, capture, losingCaptureFloors[depth]) || givesCheck(&p, capture) {
		t.Fatalf("%v in %q must lose material, stay above the floor and give no check", capture, fen)
	}
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.assess(&p, 0)
	s.moves(&p, depth, 0, unreachable, unreachable+1, false, noMove)
	searched := searchedMoves(&s.frameAt(0).order)
	if s.Prunings().LateMoves[depth] == 0 || slices.Index(searched, capture) != len(searched)-1 {
		t.Errorf("searched %v with %d late moves skipped, want late moves skipped and %v searched last",
			searched, s.Prunings().LateMoves[depth], capture)
	}
}

const movesThatGetMated = 10

func searcherTryingSavingMovesLast(t *testing.T, p *board.Position) *Searcher {
	t.Helper()
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for _, uci := range []string{"f2f3", "f2f4", "g2g3", "g2g4", "h2h3", "h2h4"} {
		s.history[chess.White][butterfly(legalMove(t, p, uci))] = -1
	}
	s.assess(p, 0)
	return s
}

func TestNoQuietMoveIsSkippedWhileEveryMoveGetsMated(t *testing.T) {
	const depth = 2
	p := positionAfter(t, backRankFEN, "")
	s := searcherTryingSavingMovesLast(t, &p)
	score := s.moves(&p, depth, 0, -MateBound, 1-MateBound, false, noMove)
	saves := s.Cutoffs()[QuietCutoff][movesThatGetMated]
	if score <= -MateBound || saves != 1 || movesThatGetMated <= lateMovesByDepth[improving][depth] {
		t.Fatalf("after %d moves that get mated the node scores %d with cutoffs %v, want a later move to save it",
			movesThatGetMated, score, s.Cutoffs()[QuietCutoff])
	}
}

func TestTheOtherQuietMovesAreSkippedOnceALaterMoveAvoidsTheMate(t *testing.T) {
	const depth = 2
	p := positionAfter(t, backRankFEN, "")
	s := searcherTryingSavingMovesLast(t, &p)
	withoutReverseFutility(s)
	s.history[chess.Black][butterfly(chess.NewMove(chess.A8, chess.A1, chess.Normal))] = historyLimit
	score := s.moves(&p, depth, 0, unreachable, unreachable+1, false, noMove)
	searched, skipped := s.frameAt(0).order.count, s.Prunings().LateMoves[depth]
	left := uint64(len(legalMoves(&p)) - movesThatGetMated - 1)
	if score <= -MateBound || searched != movesThatGetMated+1 || skipped != left || left == 0 {
		t.Fatalf("the node scores %d after searching %d moves and skipping %d; want the %d that get mated and one "+
			"that does not searched, and the other %d skipped", score, searched, skipped, movesThatGetMated, left)
	}
}

func TestSkippedQuietMovesAreNotPenalisedWhenALaterCheckCutsOff(t *testing.T) {
	const depth, check, checkHistory = 1, "a1a8", -historyScale
	p := positionAfter(t, backRankMateFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	mate := legalMove(t, &p, check)
	s.history[chess.White][butterfly(mate)] = checkHistory
	s.assess(&p, 0)
	score := s.moves(&p, depth, 0, MateBound-1, MateBound, false, noMove)
	penalised := 0
	for _, entry := range s.history[chess.White] {
		if entry < 0 {
			penalised++
		}
	}
	rewarded := s.history[chess.White][butterfly(mate)] > checkHistory
	prunings := s.Prunings()
	late := lateMovesByDepth[improving][depth]
	if score != Mate-1 || !rewarded || prunings.LateMoves[depth] == 0 || penalised != late {
		t.Fatalf("score %d, check rewarded %v, %d moves skipped, %d penalised; want mate, moves skipped and only "+
			"the %d searched penalised", score, rewarded, prunings.LateMoves[depth], penalised, late)
	}
}

func withoutLateMoves(s *Searcher) {
	never := neverLateCounts()
	s.lateMoves = &never
}

func TestANeverLateTableSkipsNothing(t *testing.T) {
	const depth = 6
	for _, off := range []bool{false, true} {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		if off {
			withoutLateMoves(s)
		}
		p := positionAfter(t, suiteFENs[1], "")
		s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
		prunings := s.Prunings()
		if skipped := sumByDepth(&prunings.LateMoves); (skipped == 0) != off {
			t.Fatalf("with the never-late table %v, %d moves were skipped", off, skipped)
		}
	}
}
