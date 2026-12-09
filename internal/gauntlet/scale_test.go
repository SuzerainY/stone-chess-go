package gauntlet

import (
	"errors"
	"math"
	"testing"
)

func TestFitScaleMatchesMurphysWorkedVectorToHisGrid(t *testing.T) {
	f, err := fitScale(murphyVector())
	if err != nil {
		t.Fatalf("fitScale: %v", err)
	}
	if !near(f.scale, 0.751, 0.001) || !near(f.rating, 1842.6, 0.1) {
		t.Errorf("s = %.4f, R = %.2f; want 0.751 ± 0.001 and 1842.6 ± 0.1", f.scale, f.rating)
	}
	for i, want := range []float64{-0.63, 0.59, 0.26, -0.31} {
		if !near(f.z[i], want, 0.01) {
			t.Errorf("scale-fit z of anchor %d = %+.4f, want %+.2f ± 0.01", i, f.z[i], want)
		}
	}
}

func mirroredAround2000(ahead penta) []sample {
	behind := penta{ahead[4], ahead[3], ahead[2], ahead[1], ahead[0]}
	return []sample{{1800, 20, ahead}, {2000, 20, penta{1, 0, 2, 0, 1}}, {2200, 20, behind}}
}

func TestFitScaleRecoversTheCurveThatScoresFitExactly(t *testing.T) {
	f, err := fitScale(mirroredAround2000(penta{2, 0, 0, 0, 6}))
	want := 2 * math.Log10(3)
	if err != nil || !near(f.scale, want, 1e-6) || !near(f.rating, 2000, 1e-6) {
		t.Fatalf("fitScale = %+v, %v; want s = 2 log10 3 = %.9f and R = 2000", f, err, want)
	}
	for i, z := range f.z {
		if !near(z, 0, 1e-6) {
			t.Errorf("scale-fit z of anchor %d = %g, want 0 on an exact fit", i, z)
		}
	}
}

func TestFitScaleStopsAtTheEdgeOfItsSearch(t *testing.T) {
	for name, c := range map[string]struct {
		ahead penta
		edge  float64
	}{"steep": {penta{1, 0, 0, 0, 19}, maxScale}, "flat": {penta{9, 0, 0, 0, 11}, minScale}} {
		if f, err := fitScale(mirroredAround2000(c.ahead)); err != nil || !near(f.scale, c.edge, 1e-9) {
			t.Errorf("%s: s = %.12f, %v; want the edge %g", name, f.scale, err, c.edge)
		}
	}
}

func TestFitScaleNeedsThreeDifferentAnchorRatings(t *testing.T) {
	v := murphyVector()
	v[1].rating = v[0].rating
	for name, samples := range map[string][]sample{"two anchors": murphyVector()[:2], "a shared rating": v[:3]} {
		if _, err := fitScale(samples); !errors.Is(err, errTooFewRatings) {
			t.Errorf("%s: fitScale = %v, want errTooFewRatings", name, err)
		}
	}
}

func TestSolveWidensItsBracketForAFlatCurve(t *testing.T) {
	lopsided := []sample{{2000, 20, penta{1, 0, 0, 0, 9999}}}
	r := solve(lopsided, minScale)
	if got := expectedScore(2000, r, minScale); !near(got, lopsided[0].score(), 1e-9) {
		t.Errorf("expected score %.12f at R %.1f, want the score %.12f", got, r, lopsided[0].score())
	}
}
