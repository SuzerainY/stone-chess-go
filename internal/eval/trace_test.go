package eval

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	walkSeed  = 7
	walks     = 40
	walkPlies = 200
	weightCap = 1000
)

var traceFENs = []string{
	"7k/8/4P3/3K4/8/8/8/8 w - - 0 1",
	"4k3/2p5/8/4P3/8/8/8/4K3 w - - 0 1",
	"8/8/P7/8/3k4/8/8/K7 w - - 0 1",
	"4k3/8/8/2b5/8/8/8/R3K3 w - - 0 1",
	"2b1kb2/8/8/8/8/8/8/2B1KB2 b - - 0 1",
}

func randomWalkPositions(t testing.TB) []board.Position {
	t.Helper()
	source := chess.SplitMix(walkSeed)
	var out []board.Position
	var legal board.MoveList
	for range walks {
		p := board.StartPosition()
		for range walkPlies {
			p.GenerateLegal(&legal)
			if legal.Len() == 0 {
				break
			}
			p.Make(legal.Moves()[below(&source, legal.Len())])
			out = append(out, p)
		}
	}
	return out
}

func below(source *chess.SplitMix, n int) int {
	return int(source.Next() % uint64(n))
}

func tracedPositions(t *testing.T) []board.Position {
	t.Helper()
	var out []board.Position
	for _, fen := range append(append(traceFENs, testFENs...), referenceFENs()...) {
		out = append(out, mustParse(t, fen))
	}
	out = append(out, positionsTwoPliesDeep(t)...)
	return append(out, randomWalkPositions(t)...)
}

func referenceFENs() []string {
	fens := make([]string, len(referenceScores))
	for i, tt := range referenceScores {
		fens[i] = tt.fen
	}
	return fens
}

func TestATraceTimesTheWeightsIsEvaluateExactly(t *testing.T) {
	tr := NewTracer()
	traced, drawish := 0, 0
	for _, p := range tracedPositions(t) {
		trace, ok := tr.Trace(&p)
		if !ok {
			continue
		}
		if got, want := trace.Evaluate(&weights), Evaluate(&p); got != want {
			t.Fatalf("%s: the trace gives %d, Evaluate %d", p.FEN(), got, want)
		}
		traced++
		drawish += indicator(trace.Drawish)
	}
	if traced < walks*walkPlies/2 || drawish == 0 {
		t.Fatalf("%d positions traced, %d of them drawish; want a large set with some drawish", traced, drawish)
	}
}

func TestEveryWeightCountsInSomeTracedPosition(t *testing.T) {
	tr := NewTracer()
	var seen [numWeights]bool
	for _, p := range tracedPositions(t) {
		trace, _ := tr.Trace(&p)
		for k, n := range trace.Counts {
			seen[k] = seen[k] || n != 0
		}
	}
	for k := range numWeights {
		if !seen[k] && k != noWeight {
			t.Errorf("weight %d never counts", k)
		}
	}
}

func TestAPositionWithABareKingHasNoTrace(t *testing.T) {
	p := mustParse(t, "7k/8/5K2/8/8/8/8/1R6 w - - 0 1")
	if _, ok := NewTracer().Trace(&p); ok {
		t.Fatal("a rook against a bare king was traced, but the mop-up is outside the weights")
	}
}

func TestThePieceSquareCountsRebuildEveryTableEntryForOtherWeights(t *testing.T) {
	tr := NewTracer()
	source := chess.SplitMix(walkSeed)
	var other Weights
	for k := range noWeight {
		other[k] = below(&source, 2*weightCap) - weightCap
	}
	for pt := range chess.NoPieceType {
		for sq := range chess.NoSquare {
			mg, eg := pieceSquare(&other, pt, sq)
			var s [numHalves]int
			for k, n := range tr.pieceSquare[pt][sq] {
				s[weightHalves[k]] += int(n) * other[k]
			}
			if s[middlegame] != mg || s[endgame] != eg || s[sideToMove] != 0 {
				t.Fatalf("%v on %v: counts give %v, the rules %d and %d", pt, sq, s, mg, eg)
			}
		}
	}
}

const truncationsInEvaluate = 3

func TestTheCoefficientsTimesTheWeightsAreWhitesScoreBeforeTruncation(t *testing.T) {
	tr := NewTracer()
	for _, p := range tracedPositions(t) {
		trace, ok := tr.Trace(&p)
		if !ok {
			continue
		}
		c := trace.Coefficients()
		linear := 0.0
		for k, x := range c {
			linear += x * float64(weights[k])
		}
		white := float64(Evaluate(&p) * whiteSign[p.Side()])
		if math.Abs(linear-white) >= truncationsInEvaluate {
			t.Fatalf("%s: the coefficients give %.3f, Evaluate %v from White's view", p.FEN(), linear, white)
		}
	}
}

func TestOnlyTunedWeightsHaveCoefficients(t *testing.T) {
	tr := NewTracer()
	for _, p := range tracedPositions(t) {
		trace, _ := tr.Trace(&p)
		if c := trace.Coefficients(); c[NumTuned] != 0 {
			t.Fatalf("%s: the sentinel has coefficient %v", p.FEN(), c[NumTuned])
		}
	}
}
