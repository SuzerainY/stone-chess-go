package eval

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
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
	traced, drawish := 0, 0
	for _, p := range tracedPositions(t) {
		trace, ok := TraceOf(&p)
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
	var seen [numWeights]bool
	for _, p := range tracedPositions(t) {
		trace, _ := TraceOf(&p)
		for k, n := range trace.Counts {
			seen[k] = seen[k] || n != 0
		}
	}
	for k := range numNamed {
		if !seen[k] {
			t.Errorf("weight %s never counts", WeightIdentifier(int(k)))
		}
	}
}

func TestAPositionWithABareKingHasNoTrace(t *testing.T) {
	p := mustParse(t, "7k/8/5K2/8/8/8/8/1R6 w - - 0 1")
	if _, ok := TraceOf(&p); ok {
		t.Fatal("a rook against a bare king was traced, but the mop-up is outside the weights")
	}
}

func randomWeights(seed uint64) Weights {
	source := chess.SplitMix(seed)
	var w Weights
	for k := range noWeight {
		w[k] = below(&source, 2*weightCap) - weightCap
	}
	return w
}

func pieceWeight(k weight) bool {
	return k <= queenValueEG || k >= firstPlacement && k < firstMobility
}

func mobilityWeightIndex(k weight) bool {
	return k >= firstMobility && k < firstDanger
}

func TestThePieceCountsGiveTheTableSumsForOtherWeights(t *testing.T) {
	other := randomWeights(walkSeed)
	tables := newPieceSquareTables(valuesOf(&other))
	for _, p := range tracedPositions(t) {
		trace, ok := TraceOf(&p)
		if !ok {
			continue
		}
		var s [numHalves]int
		for k, n := range trace.Counts {
			s[weightHalves[k]] += n * other[k] * indicator(pieceWeight(weight(k)))
		}
		want := tables.sum(&p, chess.WhitePawn, chess.NoPiece)
		if s[middlegame] != want.mg || s[endgame] != want.eg {
			t.Fatalf("%s: the piece counts give %d and %d, the tables %d and %d",
				p.FEN(), s[middlegame], s[endgame], want.mg, want.eg)
		}
	}
}

func TestTheMobilityCountsGiveTheMobilitySumsForOtherWeights(t *testing.T) {
	other := randomWeights(walkSeed)
	values := newMobilityValues(&other)
	for _, p := range tracedPositions(t) {
		trace, ok := TraceOf(&p)
		if !ok {
			continue
		}
		var s [numHalves]int
		for k, n := range trace.Counts {
			s[weightHalves[k]] += n * other[k] * indicator(mobilityWeightIndex(weight(k)))
		}
		var white, black kingAttack
		mg, eg := (values.sum(&p, chess.White, &white) - values.sum(&p, chess.Black, &black)).unpack()
		if s[middlegame] != mg || s[endgame] != eg {
			t.Fatalf("%s: the mobility counts give %d and %d, the tables %d and %d",
				p.FEN(), s[middlegame], s[endgame], mg, eg)
		}
	}
}

const truncationsInEvaluate = 3

func TestTheCoefficientsTimesTheWeightsAreWhitesScoreBeforeTruncation(t *testing.T) {
	for _, p := range tracedPositions(t) {
		trace, ok := TraceOf(&p)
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
	for _, p := range tracedPositions(t) {
		trace, _ := TraceOf(&p)
		if c := trace.Coefficients(); c[NumTuned] != 0 {
			t.Fatalf("%s: the sentinel has coefficient %v", p.FEN(), c[NumTuned])
		}
	}
}
