package search

import (
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func TestFutilityMarginsAreAHundredPlusAHundredPerPlyUpToDepthFourAndNeverSkipBeyond(t *testing.T) {
	for depth, margin := range futilityMarginsByDepth {
		want := neverPrunes
		if depth >= 1 && depth <= 4 {
			want = 100 + 100*depth
		}
		if margin != want {
			t.Errorf("the margin at depth %d is %d, want %d", depth, margin, want)
		}
	}
}

type futilityCase struct {
	name, fen string
	depth     int
	shift     int
	alpha     int
	pvWindow  bool
	want      bool
}

func futilityCases() []futilityCase {
	cases := []futilityCase{
		{name: "one ply deeper than the deepest", fen: queenUpFEN, depth: 5, shift: 100},
		{name: "a PV node, whose window is wider than one", fen: queenUpFEN, depth: 1, pvWindow: true},
		{name: "in check, where the frame holds no evaluation", fen: checkedRootFEN, depth: 1, alpha: 100},
		{name: "alpha is a mate score", fen: queenUpFEN, depth: 1, alpha: MateBound},
		{name: "alpha is just below a mate score", fen: queenUpFEN, depth: 1, alpha: MateBound - 1, want: true},
		{name: "the halfmove clock is past the table's trust", fen: lateClockFEN, depth: 1},
		{name: "the halfmove clock is within the table's trust", fen: earlierClockFEN, depth: 1, want: true},
		{name: "only king and pawns to move", fen: "4k3/8/8/8/8/8/PPPP4/4K3 w - - 0 1", depth: 1, want: true},
	}
	for depth := 1; depth <= futilityMaxDepth; depth++ {
		cases = append(cases,
			futilityCase{name: "the evaluation plus margin is alpha", fen: queenUpFEN, depth: depth, want: true},
			futilityCase{name: "the evaluation plus margin is above alpha", fen: queenUpFEN, depth: depth, shift: -1})
	}
	return cases
}

func TestANodeIsFutileOnlyWhenEveryConditionHolds(t *testing.T) {
	const ply = 2
	for _, c := range futilityCases() {
		p := positionAfter(t, c.fen, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		s.assess(&p, ply)
		margin := 100 + 100*min(c.depth, futilityMaxDepth)
		alpha := c.alpha
		if alpha == 0 {
			alpha = s.frames[ply].eval + margin + c.shift
		}
		beta := alpha + 1
		if c.pvWindow {
			beta++
		}
		want := notFutile
		if c.want {
			want = s.frames[ply].eval + margin
		}
		if got := s.skipRulesAt(&p, c.depth, ply, alpha, beta).futileScore; got != want {
			t.Errorf("%s, depth %d, window (%d, %d), evaluation %d: the futile score is %d, want %d",
				c.name, c.depth, alpha, beta, s.frames[ply].eval, got, want)
		}
	}
}

func withoutFutility(s *Searcher) {
	never := neverPruningMargins()
	s.futility = &never
}

func searcherSkippingOnlyFutileQuiets() *Searcher {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	withoutLateMoves(s)
	withoutLosingCapturesSkipped(s)
	return s
}

func firstAndTheMovesNeverFutile(p *board.Position, order *moveOrder) []chess.Move {
	var kept []chess.Move
	for i := range order.count {
		if m := order.next(i); i == 0 || !isQuiet(p, m) || checksWhenMade(p, m) {
			kept = append(kept, m)
		}
	}
	return kept
}

func TestAFutileNodeSearchesItsFirstMoveAndTheCapturesPromotionsAndChecksOnly(t *testing.T) {
	for _, c := range lateMoveCases() {
		p := positionAfter(t, c.fen, "")
		s := searcherSkippingOnlyFutileQuiets()
		quiets := quietMoves(&p)
		s.frames[0].killers = killerPair{quiets[2], quiets[4]}
		tableMove := noMove
		if c.quietHead {
			tableMove = quiets[0]
		}
		var order moveOrder
		quiet := s.quietOrderAt(&p, 0)
		order.fill(&p, legalMoves(&p), noMove, tableMove, &quiet)
		legal := order.count
		want := firstAndTheMovesNeverFutile(&p, &order)
		s.assess(&p, 0)
		s.moves(&p, c.depth, 0, unreachable, unreachable+1, false, tableMove)
		got, skipped := searchedMoves(&s.frames[0].order), s.Prunings().Futility[c.depth]
		if !slices.Equal(got, want) || skipped != uint64(legal-len(want)) || skipped == 0 {
			t.Errorf("%+v: searched %v and counted %d skipped, want %v searched of %d", c, got, skipped, want, legal)
		}
	}
}

func TestAQuietMoveOfThePreviousVariationIsSkippedBehindTheTableMove(t *testing.T) {
	const depth = 1
	p := positionAfter(t, queenUpFEN, "")
	s := searcherSkippingOnlyFutileQuiets()
	quiets := quietMoves(&p)
	s.assess(&p, 0)
	order := &s.frames[0].order
	quiet := s.quietOrderAt(&p, 0)
	order.fill(&p, legalMoves(&p), quiets[1], quiets[0], &quiet)
	order.next(0)
	rules := s.skipRulesAt(&p, depth, 0, unreachable, unreachable+1)
	s.skipMoves(&p, order, 1, depth, &rules)
	if searched := searchedMoves(order); slices.Contains(searched, quiets[1]) {
		t.Fatalf("the order keeps %v, with the variation's quiet %v", searched, quiets[1])
	}
}

func TestANodeThatSkipsFutileMovesIsWorthAtLeastTheFutileScoreStoredAsAnUpperBound(t *testing.T) {
	const depth, queenHangsFEN = 1, "6k1/8/4p3/8/8/8/3Q4/6K1 w - - 0 1"
	cases := []struct {
		name, fen, first string
		skips, raised    bool
	}{
		{"the first move loses the queen", queenHangsFEN, "d2d5", true, true},
		{"the first move keeps the queen", queenHangsFEN, "g1f1", true, true},
		{"the first move wins a queen", "6k1/8/8/3q4/8/2N5/7P/6K1 w - - 0 1", "c3d5", true, false},
		{"the first move is the only one", "7k/8/8/8/8/1p6/1P6/K7 w - - 0 1", "a1b1", false, false},
	}
	for _, c := range cases {
		p := positionAfter(t, c.fen, "")
		searched := depthOneScore(t, &p, c.first)
		s := searcherSkippingOnlyFutileQuiets()
		s.tt.advance()
		s.assess(&p, 0)
		futile := s.frames[0].eval + futilityMarginsByDepth[depth]
		want := searched
		if c.raised {
			want = futile
		}
		got := s.moves(&p, depth, 0, unreachable, unreachable+1, false, legalMove(t, &p, c.first))
		stored, skipped := s.tt.probe(p.Key()), s.Prunings().Futility[depth]
		if got != want || stored.score() != want || stored.bound() != upperBound || stored.move() != noMove ||
			(skipped != 0) != c.skips || c.skips && c.raised != (futile > searched) {
			t.Errorf("%s: scores %d, stores %d with bound %d and move %v, skipping %d; the move scores %d and "+
				"the futile score is %d", c.name, got, stored.score(), stored.bound(), stored.move(),
				skipped, searched, futile)
		}
	}
}

func TestFutileMovesAreSkippedOnlyOnceAMoveAvoidsTheMate(t *testing.T) {
	const depth = 2
	p := positionAfter(t, backRankFEN, "")
	s := searcherTryingSavingMovesLast(t, &p)
	withoutLateMoves(s)
	withoutReverseFutility(s)
	s.history[chess.Black][butterfly(chess.NewMove(chess.A8, chess.A1, chess.Normal))] = historyLimit
	score := s.moves(&p, depth, 0, unreachable, unreachable+1, false, noMove)
	searched, skipped := s.frames[0].order.count, s.Prunings().Futility[depth]
	left := uint64(len(legalMoves(&p)) - movesThatGetMated - 1)
	if score <= -MateBound || searched != movesThatGetMated+1 || skipped != left || left == 0 {
		t.Fatalf("the node scores %d after searching %d moves and skipping %d; want the %d that get mated and one "+
			"that does not searched, and the other %d skipped", score, searched, skipped, movesThatGetMated, left)
	}
}

func TestFutileMovesAreNotPenalisedWhenALaterCheckCutsOff(t *testing.T) {
	const depth, check, checkHistory, searchedBefore = 1, "a1a8", -historyScale, 1
	p := positionAfter(t, backRankMateFEN, "")
	s := searcherSkippingOnlyFutileQuiets()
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
	rewarded, skipped := s.history[chess.White][butterfly(mate)] > checkHistory, s.Prunings().Futility[depth]
	if score != Mate-1 || !rewarded || skipped == 0 || penalised != searchedBefore {
		t.Fatalf("score %d, check rewarded %v, %d moves skipped, %d penalised; want mate, moves skipped and only "+
			"the first move penalised", score, rewarded, skipped, penalised)
	}
}

func TestANeverPruningMarginTableSkipsNoFutileMove(t *testing.T) {
	const depth = 6
	for _, off := range []bool{false, true} {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		if off {
			withoutFutility(s)
		}
		p := positionAfter(t, suiteFENs[1], "")
		s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
		prunings := s.Prunings()
		if skipped := sumByDepth(&prunings.Futility); (skipped == 0) != off {
			t.Fatalf("with the never-prune table %v, %d moves were skipped", off, skipped)
		}
	}
}
