package search

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const halvedFEN = "4k3/8/8/3K4/4P3/8/8/8 w - - 60 1"

var fiftyMoveScores = []int{-MateBound + 1, -1500, -391, -7, -1, 0, 1, 7, 391, 1500, MateBound - 1}

var fiftyMoveClocks = []int{0, 1, 39, 40, 41, 50, 99, board.FiftyMovePlies, board.FiftyMovePlies + 1, math.MaxUint16}

func leafScore(p *board.Position) int {
	return fiftyMoveScaling.scale(eval.Evaluate(p), p.Halfmove())
}

func unscaledFiftyMove() fiftyMoveScales {
	var f fiftyMoveScales
	for clock := range f {
		f[clock] = fiftyMoveWhole
	}
	return f
}

func withoutFiftyMoveScale(s *Searcher) {
	unscaled := unscaledFiftyMove()
	s.fiftyMove = &unscaled
}

var fiftyMoveCases = []struct {
	score, halfmove, want int
}{
	{200, 0, 200},
	{200, 40, 200},
	{200, 41, 198},
	{200, 50, 183},
	{200, 99, 101},
	{200, 100, 100},
	{200, 101, 100},
	{200, math.MaxUint16, 100},
	{-200, 50, -183},
	{7, 41, 6},
	{-7, 41, -6},
	{1, 99, 0},
	{0, 99, 0},
}

func TestTheFiftyMoveScaleStartsAtClock40AndHalvesTheScoreByClock100(t *testing.T) {
	for _, c := range fiftyMoveCases {
		if got := fiftyMoveScaling.scale(c.score, c.halfmove); got != c.want {
			t.Errorf("%d at clock %d scales to %d, want %d", c.score, c.halfmove, got, c.want)
		}
	}
}

func halvingFiftyMove() fiftyMoveScales {
	var f fiftyMoveScales
	for clock := range f {
		f[clock] = fiftyMoveWhole / 2
	}
	return f
}

func TestTheUnscaledTableLeavesEveryScoreAsItIs(t *testing.T) {
	unscaled := unscaledFiftyMove()
	for _, clock := range fiftyMoveClocks {
		for _, score := range fiftyMoveScores {
			if got := unscaled.scale(score, clock); got != score {
				t.Errorf("unscaled, %d at clock %d scales to %d", score, clock, got)
			}
		}
	}
}

func TestTheFiftyMoveScaleKeepsTheSignAndNeverGrowsAScore(t *testing.T) {
	for clock := range math.MaxUint16 + 1 {
		for _, score := range fiftyMoveScores {
			got, mirrored := fiftyMoveScaling.scale(score, clock), fiftyMoveScaling.scale(-score, clock)
			if mirrored != -got || abs(got) > abs(score) || got*score < 0 {
				t.Fatalf("%d at clock %d scales to %d and its negation to %d", score, clock, got, mirrored)
			}
		}
	}
}

func TestTheFiftyMoveScaleNeverRisesWithTheClockAndStopsAtTheRule(t *testing.T) {
	for _, score := range fiftyMoveScores {
		last := fiftyMoveScaling.scale(score, 0)
		if last != score {
			t.Errorf("%d at clock 0 scales to %d, want it unchanged", score, last)
		}
		for clock := 1; clock <= math.MaxUint16; clock++ {
			got := fiftyMoveScaling.scale(score, clock)
			if abs(got) > abs(last) {
				t.Fatalf("%d scales to %d at clock %d, above %d one ply earlier", score, got, clock, last)
			}
			if clock > board.FiftyMovePlies && got != fiftyMoveScaling.scale(score, board.FiftyMovePlies) {
				t.Fatalf("%d at clock %d scales to %d, unlike at clock %d", score, clock, got, board.FiftyMovePlies)
			}
			last = got
		}
	}
}

func TestEveryStaticEvaluationInTheSearchReadsItsFiftyMoveTable(t *testing.T) {
	halving := halvingFiftyMove()
	p := positionAfter(t, halvedFEN, "")
	want := eval.Evaluate(&p) * (fiftyMoveWhole / 2) / fiftyMoveWhole
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	s.fiftyMove = &halving
	s.assess(&p, 1)
	if got := s.frameAt(1).eval; got != want {
		t.Errorf("the frame holds %d, want the halved evaluation %d", got, want)
	}
	if got := s.quiesce(&p, 1, -Infinity, Infinity); got != want {
		t.Errorf("quiescence stands pat at %d, want the halved evaluation %d", got, want)
	}
	if got, _ := terminal(s.fiftyMove, &p, MaxPly); got != want {
		t.Errorf("the ply limit scores %d, want the halved evaluation %d", got, want)
	}
}

func abs(v int) int {
	return max(v, -v)
}

const (
	rookEnding      = "8/8/8/3k4/8/8/8/R3K3 w - - %d 1"
	rookEndingDepth = 7
)

func searchedRookEnding(t *testing.T, fixture func(*Searcher), fen string) int {
	t.Helper()
	p := positionAfter(t, fen, "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	fixture(s)
	return s.Search(&p, &Limits{Depth: rookEndingDepth, Nodes: NoNodeLimit}).Score
}

func TestAWonScoreFallsAsTheClockRisesPastTheKnee(t *testing.T) {
	scaled := func(*Searcher) {}
	fresh := searchedRookEnding(t, withoutFiftyMoveScale, fmt.Sprintf(rookEnding, 0))
	last := searchedRookEnding(t, scaled, fmt.Sprintf(rookEnding, 0))
	if last != fresh {
		t.Fatalf("at clock 0 the scaled search scores %d, the unscaled %d", last, fresh)
	}
	for _, clock := range []int{50, 65, 80} {
		fen := fmt.Sprintf(rookEnding, clock)
		if unscaled := searchedRookEnding(t, withoutFiftyMoveScale, fen); unscaled != fresh {
			t.Fatalf("unscaled, clock %d scores %d, clock 0 %d", clock, unscaled, fresh)
		}
		got := searchedRookEnding(t, scaled, fen)
		if got <= Draw || got >= last {
			t.Errorf("at clock %d the won rook ending scores %d, want between %d and %d", clock, got, Draw, last)
		}
		last = got
	}
}

func TestAMateKeepsItsExactDistanceAsTheClockRises(t *testing.T) {
	const depth = 6
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for _, c := range []struct{ halfmove, want int }{
		{0, Mate - 5}, {50, Mate - 5}, {80, Mate - 5}, {90, Mate - 5}, {95, Mate - 5}, {96, Draw},
	} {
		p := positionAfter(t, fmt.Sprintf(lateRookMate, c.halfmove), "")
		if got := s.Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit}).Score; got != c.want {
			t.Errorf("at clock %d the mate scores %d, want %d", c.halfmove, got, c.want)
		}
	}
}
