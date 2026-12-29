package search

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func isQuiescenceMove(p *board.Position, m chess.Move) bool {
	if m.Kind() == chess.Promotion {
		return m.Promotion() == chess.Queen
	}
	return p.IsCapture(m) && see(p, m, 0)
}

func legalMoves(p *board.Position) []chess.Move {
	var list board.MoveList
	p.GenerateLegal(&list)
	return append([]chess.Move(nil), list.Moves()...)
}

func oracleTerminal(p *board.Position, ply int) (int, bool) {
	if ply == MaxPly {
		return staticEval(p), true
	}
	if p.IsDraw(ply) {
		return Draw, true
	}
	return 0, false
}

func childScore(p *board.Position, m chess.Move, depth, ply, iteration int) int {
	u := p.Make(m)
	defer p.Unmake(m, u)
	if score, ok := oracleTerminal(p, ply+1); ok {
		return -score
	}
	if depth == 1 {
		return -quiescenceOracle(p, ply+1)
	}
	return -minimax(p, depth-1, ply+1, iteration)
}

func quiescenceOracle(p *board.Position, ply int) int {
	moves := legalMoves(p)
	if p.InCheck() {
		best := mated(ply)
		for _, m := range moves {
			best = max(best, childScore(p, m, 1, ply, 0))
		}
		return best
	}
	best := staticEval(p)
	for _, m := range moves {
		if isQuiescenceMove(p, m) {
			best = max(best, childScore(p, m, 1, ply, 0))
		}
	}
	return best
}

func minimax(p *board.Position, depth, ply, iteration int) int {
	moves := legalMoves(p)
	if len(moves) == 0 {
		return noMoveScore(p, ply)
	}
	depth += extensionOf(p, ply, iteration)
	best := -Infinity
	for _, m := range moves {
		best = max(best, childScore(p, m, depth, ply, iteration))
	}
	return best
}

var oracleFENs = []string{
	"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
	"4k3/8/4p3/3p4/8/8/8/3QK3 w - - 0 1",
	"r3k3/1P6/8/8/3n4/8/6p1/4K2R w K - 0 1",
	"1r4k1/5ppp/8/8/8/8/1N3PPP/4R1K1 b - - 0 1",
	"8/8/3k4/8/2pP4/8/8/4K3 b - d3 0 1",
	"4k3/8/8/2b5/8/2N5/1q6/R3K3 w Q - 0 1",
}

func TestAlphaBetaScoresMatchPlainMinimax(t *testing.T) {
	const deepest = 3
	for _, fen := range oracleFENs {
		for depth := 1; depth <= deepest; depth++ {
			p := positionAfter(t, fen, "")
			want := minimax(&p, depth, 0, depth)
			s := searcherAt(&p)
			withoutPruning(s)
			if got := s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit}); got.Score != want {
				t.Fatalf("depth %d on %q scores %d, minimax gives %d", depth, fen, got.Score, want)
			}
		}
	}
}

func TestTerminalRulesRunInTheRoadmapOrder(t *testing.T) {
	drawnAtTheLimit := positionAfter(t, "8/8/8/4k3/8/8/8/4K3 w - - 0 1", "")
	s := searcherAt(&drawnAtTheLimit)
	s.stack.Reset(&drawnAtTheLimit)
	if score, ok := s.terminal(&drawnAtTheLimit, MaxPly); !ok || score != staticEval(&drawnAtTheLimit) {
		t.Fatalf("at the ply limit a drawn position scores %d, %v, want its evaluation", score, ok)
	}
	if score, ok := s.terminal(&drawnAtTheLimit, 1); !ok || score != Draw {
		t.Fatalf("a drawn node scores %d, %v, want a draw", score, ok)
	}
	open := positionAfter(t, suiteFENs[0], "")
	if _, ok := s.terminal(&open, 1); ok {
		t.Fatal("an undecided node is treated as terminal")
	}
}

func TestDepthZeroEntersQuiescence(t *testing.T) {
	p := positionAfter(t, "4k3/8/8/3q4/8/8/8/3RK3 w - - 0 1", "")
	got := searcherAt(&p).negamax(&p, 0, 1, -Infinity, Infinity, false)
	if want := quiescenceOracle(&p, 1); got != want || got <= staticEval(&p) {
		t.Fatalf("depth 0 scores %d, want the quiescence score %d above the evaluation %d",
			got, want, staticEval(&p))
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
	return childScore(p, legalMove(t, p, uci), 1, 0, 1)
}

func TestTiedBestMovesKeepTheFirstSearched(t *testing.T) {
	const fen = "k7/8/1K6/8/8/8/7R/3R4 w - - 0 1"
	p := positionAfter(t, fen, "")
	if first, second := depthOneScore(t, &p, "d1d8"), depthOneScore(t, &p, "h2h8"); first != second {
		t.Fatalf("d1d8 scores %d and h2h8 scores %d, want the two mates in one tied", first, second)
	}
	if got := searchTo(t, fen, "", 1); got.Best.String() != "d1d8" {
		t.Fatalf("best move %v, want d1d8, the first of the tied moves searched", got.Best)
	}
}

func TestAMoveReachingBetaCutsOffItsSiblings(t *testing.T) {
	p := positionAfter(t, suiteFENs[0], "")
	var list board.MoveList
	p.GenerateLegal(&list)
	beta := depthOneScore(t, &p, list.Moves()[0].String())
	s := searcherAt(&p)
	if score := s.moves(&p, 1, 0, beta-1, beta, false, noMove); score != beta || s.nodes != 1 {
		t.Fatalf("the first move reaches beta %d, yet the node scores %d after %d children", beta, score, s.nodes)
	}
}
