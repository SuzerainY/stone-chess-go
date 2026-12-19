package eval

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const centringTolerance = 1e-9

func randomTuned(seed uint64) [NumTuned]float64 {
	w := randomWeights(seed)
	var p [NumTuned]float64
	for k := range p {
		p[k] = float64(w[k])
	}
	return p
}

func linearScore(c *Coefficients, p *[NumTuned]float64) float64 {
	s := 0.0
	for k, x := range p {
		s += c[k] * x
	}
	return s
}

func TestCentringLeavesEveryTracedScoreUnchanged(t *testing.T) {
	before := randomTuned(walkSeed)
	after := before
	CentrePlacement(&after)
	for _, p := range tracedPositions(t) {
		trace, ok := TraceOf(&p)
		if !ok {
			continue
		}
		c := trace.Coefficients()
		b, a := linearScore(&c, &before), linearScore(&c, &after)
		if math.Abs(a-b) > centringTolerance*(math.Abs(b)+1) {
			t.Fatalf("%s: %.9f before centring, %.9f after", p.FEN(), b, a)
		}
	}
}

func TestCentredTablesAverageZeroOverTheSquaresAPieceCanStandOn(t *testing.T) {
	p := randomTuned(walkSeed)
	CentrePlacement(&p)
	for h := range numPlacedHalves {
		for pt := range chess.NoPieceType {
			sum := 0.0
			for b := occupiable[pt]; b != 0; {
				sum += p[placementWeight(half(h), pt, b.PopLSB())]
			}
			if math.Abs(sum) > centringTolerance*weightCap*chess.NumSquares {
				t.Errorf("half %d, %v: the table sums to %g after centring", h, pt, sum)
			}
		}
	}
}

func TestCentringLeavesAPawnsFirstAndLastRanksAlone(t *testing.T) {
	before := randomTuned(walkSeed)
	after := before
	CentrePlacement(&after)
	for h := range numPlacedHalves {
		for b := ^occupiable[chess.Pawn]; b != 0; {
			k := placementWeight(half(h), chess.Pawn, b.PopLSB())
			if after[k] != before[k] {
				t.Errorf("weight %s moved from %v to %v", WeightIdentifier(int(k)), before[k], after[k])
			}
		}
	}
}

func TestOnlyPawnsHaveSquaresTheyCannotStandOn(t *testing.T) {
	for pt := range chess.NoPieceType {
		if want := chess.NumSquares - 2*chess.NumFiles*indicator(pt == chess.Pawn); occupiable[pt].Count() != want {
			t.Errorf("%v can stand on %d squares, want %d", pt, occupiable[pt].Count(), want)
		}
	}
}
