package search

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

func minimax(p *board.Position, depth, ply int) int {
	if ply > 0 {
		if score, ok := leaf(p, depth, ply); ok {
			return score
		}
	}
	var list board.MoveList
	p.GenerateLegal(&list)
	if list.Len() == 0 {
		return noMoveScore(p, ply)
	}
	best := -Infinity
	for _, m := range list.Moves() {
		u := p.Make(m)
		best = max(best, -minimax(p, depth-1, ply+1))
		p.Unmake(m, u)
	}
	return best
}

func TestAlphaBetaScoresMatchPlainMinimax(t *testing.T) {
	const deepest = 3
	for _, fen := range suiteFENs {
		for depth := 1; depth <= deepest; depth++ {
			p := positionAfter(t, fen, "")
			want := minimax(&p, depth, 0)
			if got := NewSearcher(ignoreInfo).Search(&p, Limits{Depth: depth, Nodes: NoNodeLimit}); got.Score != want {
				t.Fatalf("depth %d on %q scores %d, minimax gives %d", depth, fen, got.Score, want)
			}
		}
	}
}

func TestLeafRulesRunInTheRoadmapOrder(t *testing.T) {
	drawnAtTheLimit := positionAfter(t, "8/8/8/4k3/8/8/8/4K3 w - - 0 1", "")
	if score, ok := leaf(&drawnAtTheLimit, 3, MaxPly); !ok || score != eval.Evaluate(&drawnAtTheLimit) {
		t.Fatalf("at the ply limit a drawn position scores %d, %v, want its evaluation", score, ok)
	}
	if score, ok := leaf(&drawnAtTheLimit, 0, 1); !ok || score != Draw {
		t.Fatalf("a drawn leaf scores %d, %v, want a draw before the evaluation", score, ok)
	}
	open := positionAfter(t, suiteFENs[0], "")
	if _, ok := leaf(&open, 1, 1); ok {
		t.Fatal("a node with depth left is treated as a leaf")
	}
}

func TestNoLegalMoveScoresMateOrStalemate(t *testing.T) {
	mated := positionAfter(t, "k6R/8/1K6/8/8/8/8/8 b - - 0 1", "")
	if got := noMoveScore(&mated, 3); got != -Mate+3 {
		t.Fatalf("checkmate at ply 3 scores %d, want %d", got, -Mate+3)
	}
	stalemated := positionAfter(t, "k7/8/1Q6/8/8/8/8/K7 b - - 0 1", "")
	if got := noMoveScore(&stalemated, 3); got != Draw {
		t.Fatalf("stalemate scores %d, want %d", got, Draw)
	}
}

func depthOneScore(t *testing.T, p *board.Position, uci string) int {
	t.Helper()
	m := legalMove(t, p, uci)
	u := p.Make(m)
	score := -minimax(p, 0, 1)
	p.Unmake(m, u)
	return score
}

func TestTiedBestMovesKeepTheFirstSearched(t *testing.T) {
	const fen = "4k3/8/8/8/8/8/8/1N2K1N1 w - - 0 1"
	p := positionAfter(t, fen, "")
	if first, second := depthOneScore(t, &p, "b1c3"), depthOneScore(t, &p, "g1f3"); first != second {
		t.Fatalf("b1c3 scores %d and g1f3 scores %d, want the mirrored knight moves tied", first, second)
	}
	if got := searchTo(t, fen, "", 1); got.Best.String() != "b1c3" {
		t.Fatalf("best move %v, want b1c3, the first of the tied moves searched", got.Best)
	}
}

func TestAMoveReachingBetaCutsOffItsSiblings(t *testing.T) {
	p := positionAfter(t, suiteFENs[0], "")
	var list board.MoveList
	p.GenerateLegal(&list)
	beta := depthOneScore(t, &p, list.Moves()[0].String())
	s := NewSearcher(ignoreInfo)
	if score := s.moves(&p, 1, 0, beta-1, beta, false); score != beta || s.nodes != 1 {
		t.Fatalf("the first move reaches beta %d, yet the node scores %d after %d children", beta, score, s.nodes)
	}
}
