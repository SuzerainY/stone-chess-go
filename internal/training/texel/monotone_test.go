package texel

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	projectionCases  = 200
	projectionLength = 7
	projectionCap    = 50
	projectionError  = 1e-9
)

func nearestOrdered(y []float64) []float64 {
	out := make([]float64, len(y))
	for i := range y {
		best := math.Inf(-1)
		for j := 0; j <= i; j++ {
			low := math.Inf(1)
			for k := i; k < len(y); k++ {
				sum := 0.0
				for _, v := range y[j : k+1] {
					sum += v
				}
				low = min(low, sum/float64(k-j+1))
			}
			best = max(best, low)
		}
		out[i] = best
	}
	return out
}

func projectedValues(y []float64) []float64 {
	var p Params
	table := make([]int, len(y))
	for i, v := range y {
		table[i] = i
		p[i] = v
	}
	projectTable(&p, table)
	return p[:len(y)]
}

func TestTheProjectionIsTheNearestNonDecreasingTable(t *testing.T) {
	source := chess.NumberedSplitMix(7, 0)
	for range projectionCases {
		y := make([]float64, 1+source.Below(projectionLength))
		for i := range y {
			y[i] = float64(source.Below(2*projectionCap+1) - projectionCap)
		}
		got, want := projectedValues(y), nearestOrdered(y)
		for i := range y {
			if math.Abs(got[i]-want[i]) > projectionError {
				t.Fatalf("%v projected to %v, want %v", y, got, want)
			}
		}
	}
}

func TestTheProjectionLeavesAnOrderedTableAlone(t *testing.T) {
	y := []float64{-3, -3, 0, 2.5, 2.5, 9}
	got := projectedValues(y)
	for i := range y {
		if got[i] != y[i] {
			t.Fatalf("%v projected to %v", y, got)
		}
	}
}

func monotoneIndices() map[int]bool {
	in := map[int]bool{}
	for _, table := range monotoneTables {
		for _, k := range table {
			in[k] = true
		}
	}
	return in
}

func TestTheProjectionMovesOnlyMobilityAndDangerAndTwiceIsOnce(t *testing.T) {
	source := chess.NumberedSplitMix(8, 0)
	raw := randomParams(&source, weightCap)
	p := raw
	project(&p)
	in := monotoneIndices()
	for k := range p {
		if !in[k] && p[k] != raw[k] {
			t.Fatalf("weight %s moved from %v to %v", eval.WeightIdentifier(k), raw[k], p[k])
		}
	}
	once := p
	project(&p)
	if p != once {
		t.Fatal("a second projection changed the weights")
	}
}

func TestCentringAProjectionKeepsItsOrderAndThePins(t *testing.T) {
	source := chess.NumberedSplitMix(8, 1)
	p := randomParams(&source, weightCap)
	project(&p)
	centre(&p)
	requireOrdered(t, &p)
	for k := range p {
		if eval.Pinned(k) && p[k] != 0 {
			t.Errorf("pinned weight %s is %v after projecting and centring", eval.WeightIdentifier(k), p[k])
		}
	}
}

func requireOrdered(t *testing.T, p *Params) {
	t.Helper()
	for _, table := range monotoneTables {
		for i := 1; i < len(table); i++ {
			if p[table[i]] < p[table[i-1]] {
				t.Errorf("%s = %v falls to %s = %v", eval.WeightIdentifier(table[i-1]), p[table[i-1]],
					eval.WeightIdentifier(table[i]), p[table[i]])
			}
		}
	}
}

func TestTheTablesProjectedAreEachMobilityTableAndTheDangerTable(t *testing.T) {
	if want := len(mobilePieces)*numHalves + 1; len(monotoneTables) != want {
		t.Fatalf("%d tables projected, want %d", len(monotoneTables), want)
	}
	if danger := monotoneTables[len(monotoneTables)-1]; len(danger) != eval.DangerEntries() {
		t.Errorf("the danger table has %d entries, want %d", len(danger), eval.DangerEntries())
	}
}

func TestAFitLeavesEveryMonotoneTableInOrderAfterRounding(t *testing.T) {
	source := chess.NumberedSplitMix(9, 2)
	truth := randomParams(&source, weightCap)
	raw := plusNoise(&truth, 9)
	start := centred(&raw)
	f := testFit()
	got := f.Run(syntheticSet(9, &truth), &start, &everything, 0)
	w := Rounded(&got)
	rounded := ParamsOf(&w)
	requireOrdered(t, &rounded)
}
