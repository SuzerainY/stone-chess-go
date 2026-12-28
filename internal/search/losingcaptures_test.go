package search

import (
	"slices"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestLosingCaptureFloorsAreMinusAHundredPerPlyUpToDepthFour(t *testing.T) {
	for depth, floor := range losingCaptureFloors {
		want := anyExchange
		if depth >= 1 && depth <= 4 {
			want = -100 * depth
		}
		if floor != want {
			t.Errorf("the floor at depth %d is %d, want %d", depth, floor, want)
		}
	}
	p := positionAfter(t, "4k3/8/4p3/3p4/8/8/8/3QK3 w - - 0 1", "")
	if !see(&p, legalMove(t, &p, "d1d5"), anyExchange) {
		t.Error("a queen given up for a pawn falls below the floor of no floor")
	}
}

func searchedAfter(t *testing.T, fen, tableMove string, depth int) (*Searcher, []chess.Move) {
	t.Helper()
	p := positionAfter(t, fen, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	withoutLateMoves(s)
	first := noMove
	if tableMove != "" {
		first = legalMove(t, &p, tableMove)
	}
	s.assess(&p, 0)
	s.moves(&p, depth, 0, unreachable, unreachable+1, false, first)
	return s, searchedMoves(&s.frameAt(0).order)
}

func TestACaptureIsSkippedOnlyWhenItsExchangeFallsBelowTheFloorOfItsDepth(t *testing.T) {
	cases := []struct {
		fen, capture string
		value        int
	}{
		{"6k1/8/4p3/3p4/8/1B6/Q7/6K1 w - - 0 1", "b3d5", -100},
		{"6k1/8/4p3/3p4/8/2N5/8/6K1 w - - 0 1", "c3d5", -200},
		{"6k1/8/4p3/3p4/8/2N5/3R4/6K1 w - - 0 1", "d2d5", -300},
		{"6k1/8/4p3/3p4/8/8/3R4/6K1 w - - 0 1", "d2d5", -400},
		{"6k1/8/4p3/3n4/8/2N5/3Q4/6K1 w - - 0 1", "d2d5", -500},
	}
	for _, c := range cases {
		p := positionAfter(t, c.fen, "")
		capture := legalMove(t, &p, c.capture)
		if !seeScores(&p, capture, c.value) {
			t.Fatalf("SEE of %s in %q is not %d", c.capture, c.fen, c.value)
		}
		for depth := 1; depth <= losingCaptureMaxDepth+1; depth++ {
			_, searched := searchedAfter(t, c.fen, "g1f1", depth)
			want := depth > losingCaptureMaxDepth || c.value >= -100*depth
			if got := slices.Contains(searched, capture); got != want {
				t.Errorf("%s in %q, SEE %d, at depth %d: searched %v, want %v",
					c.capture, c.fen, c.value, depth, got, want)
			}
		}
	}
}

func TestALosingCaptureSearchedFirstOrGivingCheckIsNotSkipped(t *testing.T) {
	cases := []struct{ name, fen, tableMove, capture string }{
		{"searched first as the table's move", "6k1/8/4p3/3p4/8/8/3R4/6K1 w - - 0 1", "d2d5", "d2d5"},
		{"giving check, the defender pinned", "4k3/3n4/8/1B2p3/8/8/8/4RK2 w - - 0 1", "f1f2", "e1e5"},
		{"uncovering a check", "4k3/8/2p5/3p4/4B3/8/8/4RK2 w - - 0 1", "f1f2", "e4d5"},
	}
	for _, c := range cases {
		p := positionAfter(t, c.fen, "")
		capture := legalMove(t, &p, c.capture)
		if see(&p, capture, losingCaptureFloors[1]) {
			t.Fatalf("%s: %s in %q does not fall below the floor", c.name, c.capture, c.fen)
		}
		if s, searched := searchedAfter(t, c.fen, c.tableMove, 1); !slices.Contains(searched, capture) {
			t.Errorf("%s: %s in %q was skipped; %d captures were",
				c.name, c.capture, c.fen, s.Prunings().LosingCaptures[1])
		}
	}
}

func TestAQuietMoveThatLosesMaterialIsNotSkippedAsALosingCapture(t *testing.T) {
	const fen, hangsTheQueen, depth = "6k1/8/4p3/8/8/8/3Q4/6K1 w - - 0 1", "d2d5", 1
	p := positionAfter(t, fen, "")
	quiet := legalMove(t, &p, hangsTheQueen)
	if see(&p, quiet, losingCaptureFloors[depth]) || givesCheck(&p, quiet) {
		t.Fatalf("%s in %q must fall below the floor and give no check", hangsTheQueen, fen)
	}
	if _, searched := searchedAfter(t, fen, "g1f1", depth); !slices.Contains(searched, quiet) {
		t.Errorf("the quiet %s in %q was skipped", hangsTheQueen, fen)
	}
}

func TestNoLosingCaptureIsSkippedWhileEveryMoveGetsMated(t *testing.T) {
	const fen, getsMated, losing, depth = "r6k/8/7p/6pR/8/8/1PPPPPPP/6K1 w - - 0 1", "g1h1", "h5g5", 2
	p := positionAfter(t, fen, "")
	capture := legalMove(t, &p, losing)
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.previous.keep([]chess.Move{capture})
	s.assess(&p, 0)
	score := s.moves(&p, depth, 0, -MateBound, 1-MateBound, true, legalMove(t, &p, getsMated))
	second, skipped := s.frameAt(0).order.searched(1), s.Prunings().LosingCaptures[depth]
	if see(&p, capture, losingCaptureFloors[depth]) || second != capture || skipped != 0 || score <= -MateBound {
		t.Fatalf("after %s the node searched %v, skipped %d captures and scores %d; want %s searched, "+
			"losing as it is, and a later move to avoid the mate", getsMated, second, skipped, score, losing)
	}
}

func specialCaptures(p *board.Position) []chess.Move {
	return slices.DeleteFunc(legalMoves(p), func(m chess.Move) bool {
		return !p.IsCapture(m) || m.Kind() == chess.Normal
	})
}

func TestNoPromotionOrEnPassantCaptureFallsBelowAnyFloor(t *testing.T) {
	const seed, games, plies = 9, 200, 160
	var kinds [chess.NumMoveKinds]int
	positions := randomPlayoutPositions(seed, games, plies)
	for i := range positions {
		p := &positions[i]
		for _, m := range specialCaptures(p) {
			kinds[m.Kind()]++
			if !see(p, m, losingCaptureFloors[1]) {
				t.Fatalf("%v in %q falls below the floor at depth 1", m, p.FEN())
			}
		}
	}
	if kinds[chess.Promotion] == 0 || kinds[chess.EnPassant] == 0 {
		t.Fatalf("captures by kind %v: the test needs promotions and en passant", kinds)
	}
}

func withoutLosingCapturesSkipped(s *Searcher) {
	floors := anyExchangeFloors()
	s.losingCaptures = &floors
}

func TestATableWithoutFloorsSkipsNoCapture(t *testing.T) {
	const depth = 6
	for _, off := range []bool{false, true} {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		if off {
			withoutLosingCapturesSkipped(s)
		}
		p := positionAfter(t, suiteFENs[1], "")
		s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
		prunings := s.Prunings()
		if skipped := sumByDepth(&prunings.LosingCaptures); (skipped == 0) != off {
			t.Fatalf("with no floors %v, %d captures were skipped", off, skipped)
		}
	}
}
