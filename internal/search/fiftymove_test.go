package search

import (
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
