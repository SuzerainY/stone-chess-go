package gauntlet

import (
	"errors"
	"math"
	"testing"
)

func murphyVector() []sample {
	return []sample{
		{1720, 20, penta{10, 22, 70, 60, 38}},
		{1793, 16, penta{14, 30, 76, 50, 30}},
		{1991, 19, penta{48, 62, 60, 22, 8}},
		{2212, 18, penta{110, 56, 28, 5, 1}},
	}
}

func near(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

func TestFitRatingMatchesMurphysWorkedVector(t *testing.T) {
	f, err := fitRating(murphyVector())
	if err != nil {
		t.Fatalf("fitRating: %v", err)
	}
	checks := []struct {
		name           string
		got, want, tol float64
	}{
		{"rating", f.rating, 1854.0, 0.05},
		{"games SE", f.seGames, 8.21, 0.005},
		{"anchor SE", f.seAnchors, 4.83, 0.005},
		{"total 95% bar", f.total95(), 18.7, 0.05},
		{"games-only 95% bar", f.games95(), 16.1, 0.05},
	}
	for i, w := range []float64{0.279, 0.313, 0.278, 0.130} {
		checks = append(checks, struct {
			name           string
			got, want, tol float64
		}{"weight", f.anchors[i].weight, w, 0.0005})
	}
	for i, p := range []float64{0.684, 0.587, 0.312, 0.113} {
		checks = append(checks, struct {
			name           string
			got, want, tol float64
		}{"expected score", f.anchors[i].expected, p, 0.0005})
	}
	for _, c := range checks {
		if !near(c.got, c.want, c.tol) {
			t.Errorf("%s = %.4f, want %.4f ± %g", c.name, c.got, c.want, c.tol)
		}
	}
}

func TestPerformanceMatchesMurphysWorkedVector(t *testing.T) {
	for i, want := range []float64{1803, 1838, 1883, 1929} {
		if got := murphyVector()[i].performance(); !near(got, want, 0.5) {
			t.Errorf("performance against anchor %d = %.1f, want %.0f", i, got, want)
		}
	}
}

func TestFitRatingAgainstOneAnchorIsItsPerformance(t *testing.T) {
	s := sample{2000, 10, penta{20, 30, 60, 50, 40}}
	f, err := fitRating([]sample{s})
	if err != nil {
		t.Fatalf("fitRating: %v", err)
	}
	if want := s.performance(); !near(f.rating, want, 1e-6) {
		t.Errorf("rating = %.6f, want the performance %.6f", f.rating, want)
	}
}

func TestFitRatingOfAnEvenScoreIsTheAnchorsRating(t *testing.T) {
	f, err := fitRating([]sample{{1991, 19, penta{10, 20, 40, 20, 10}}})
	if err != nil || !near(f.rating, 1991, 1e-6) || !near(f.anchors[0].z, 0, 1e-9) {
		t.Errorf("fitRating = %+v, %v; want 1991 with z 0", f, err)
	}
}

func TestFitRatingOfMirroredScoresIsTheMidpoint(t *testing.T) {
	f, err := fitRating([]sample{{1800, 20, penta{5, 10, 30, 40, 15}}, {2200, 20, penta{15, 40, 30, 10, 5}}})
	if err != nil || !near(f.rating, 2000, 1e-6) {
		t.Errorf("rating = %.6f, %v; want 2000", f.rating, err)
	}
}

func TestFitRatingRisesWithTheScore(t *testing.T) {
	low, errLow := fitRating([]sample{{1900, 20, penta{30, 40, 60, 40, 30}}})
	high, errHigh := fitRating([]sample{{1900, 20, penta{29, 40, 60, 40, 31}}})
	if errLow != nil || errHigh != nil || high.rating <= low.rating {
		t.Errorf("ratings %.3f then %.3f (%v, %v); want the second higher", low.rating, high.rating, errLow, errHigh)
	}
}

func TestTheGamesOnlyBarIgnoresTheAnchorsErrors(t *testing.T) {
	precise, sloppy := murphyVector(), murphyVector()
	for i := range sloppy {
		sloppy[i].margin *= 3
	}
	a, errA := fitRating(precise)
	b, errB := fitRating(sloppy)
	if errA != nil || errB != nil || a.games95() != b.games95() || b.total95() <= a.total95() {
		t.Errorf("games bars %.3f and %.3f, totals %.3f and %.3f; want equal games bars and a wider total",
			a.games95(), b.games95(), a.total95(), b.total95())
	}
}

func TestFitRatingRefusesScoresWithNoFiniteRating(t *testing.T) {
	cases := []struct {
		name    string
		samples []sample
		want    error
	}{
		{"all lost", []sample{{1720, 20, penta{9, 0, 0, 0, 0}}, {1991, 19, penta{4, 0, 0, 0, 0}}}, errNoFiniteEstimate},
		{"all won", []sample{{1720, 20, penta{0, 0, 0, 0, 9}}}, errNoFiniteEstimate},
		{"one pair", []sample{{1720, 20, penta{0, 0, 1, 0, 0}}}, errTooFewPairs},
	}
	for _, c := range cases {
		if _, err := fitRating(c.samples); !errors.Is(err, c.want) {
			t.Errorf("%s: fitRating = %v, want %v", c.name, err, c.want)
		}
	}
}
