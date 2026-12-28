package search

import (
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const perpetualAgainstAnExtraQueenFEN = "Q7/Qp5k/1p4p1/4q3/8/7P/6P1/7K b - - 0 1"

func extensionOf(p *board.Position, ply, iteration int) int {
	if p.InCheck() && ply > 0 && ply < extensionPliesPerIteration*iteration {
		return 1
	}
	return 0
}

func depthLeftAfter(t *testing.T, p *board.Position, iteration int, line []chess.Move) int {
	t.Helper()
	left := iteration
	for ply, m := range line {
		left += extensionOf(p, ply, iteration) - 1
		p.Make(legalMove(t, p, m.String()))
	}
	return left
}

func TestOnlyANodeInCheckBelowTheRootAndTheLimitIsExtended(t *testing.T) {
	const depth, limit = 5, 6
	tests := []struct {
		name    string
		ply     int
		inCheck bool
		want    int
	}{
		{"the root in check", 0, true, depth - 1},
		{"in check at the first ply", 1, true, depth},
		{"not in check at the first ply", 1, false, depth - 1},
		{"in check just inside the limit", limit - 1, true, depth},
		{"in check at the limit", limit, true, depth - 1},
		{"in check beyond the limit", limit + 1, true, depth - 1},
	}
	for _, tt := range tests {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		s.extensionLimit = limit
		s.frameAt(tt.ply).inCheck = tt.inCheck
		got := s.fullDepth(depth, tt.ply)
		if got != tt.want || s.Extended() != boolCount(tt.want == depth) {
			t.Errorf("%s: moves searched at depth %d, counted %d times, want depth %d, counted only when extended",
				tt.name, got, s.Extended(), tt.want)
		}
	}
}

func TestTheExtensionLimitIsTwiceTheIterationsDepth(t *testing.T) {
	p := positionAfter(t, middlegameFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for depth := 1; depth <= 4; depth++ {
		s.root(&p, legalMoves(&p), depth, -Infinity, Infinity)
		if s.extensionLimit != 2*depth {
			t.Fatalf("the iteration to depth %d extends below ply %d, want %d", depth, s.extensionLimit, 2*depth)
		}
	}
}

func TestEveryEvasionIsSearchedAtTheNodesDepthAndStoredAtItsOwn(t *testing.T) {
	const ply, depth, limit = 1, 2, 4
	for _, window := range [][2]int{{-Infinity, Infinity}, {Mate - 1, Mate}} {
		p := positionAfter(t, checkedRootFEN, "")
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		withoutReverseFutility(s)
		s.tt.advance()
		s.extensionLimit = limit
		s.negamax(&p, depth, ply, window[0], window[1], false)
		if got := s.tt.probe(p.Key()).depth(); got != depth {
			t.Fatalf("window %v: the node in check is stored at depth %d, want its own depth %d", window, got, depth)
		}
		for _, m := range legalMoves(&p) {
			u := p.Make(m)
			if got := s.tt.probe(p.Key()).depth(); got != depth {
				t.Errorf("window %v: the evasion %v was searched at depth %d, want %d", window, m, got, depth)
			}
			p.Unmake(m, u)
		}
	}
}

func TestAPerpetualCheckAgainstAnExtraQueenIsADrawFromDepthSevenWithOneTable(t *testing.T) {
	const first, last = 7, 16
	var reports []depthReport
	s := newReportingSearcher(&reports)
	reportsTo(t, s, &reports, perpetualAgainstAnExtraQueenFEN, "", last)
	if lost := reports[first-2].score; lost >= Draw {
		t.Fatalf("depth %d scores %d: the test needs the perpetual out of sight", first-1, lost)
	}
	for i, r := range reports[first-1:] {
		if r.score != Draw {
			t.Fatalf("depth %d: best %s scoring %d, want a draw", first+i, r.best, r.score)
		}
	}
}

func TestCheckExtensionsStayWithinANodeBoundWhenBothKingsAreExposed(t *testing.T) {
	const bound = 1_000_000
	got := searchTo(t, "1q1q1q2/1k6/8/2QqQq2/2qQqQ2/8/1K6/1Q1Q1Q2 w - - 0 1", "", 4)
	if got.Nodes > bound {
		t.Fatalf("depth 4 searched %d nodes, want at most %d", got.Nodes, bound)
	}
}

func TestASearchClearsTheExtendedCount(t *testing.T) {
	p := positionAfter(t, perpetualFEN, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.Search(&p, &Limits{Depth: 4, Nodes: NoNodeLimit})
	first := s.Extended()
	s.NewGame()
	s.Search(&p, &Limits{Depth: 4, Nodes: NoNodeLimit})
	if second := s.Extended(); first == 0 || second != first {
		t.Fatalf("the same search extends %d nodes after %d, want the same count above 0", second, first)
	}
}
