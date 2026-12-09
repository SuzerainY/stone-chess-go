package gauntlet

import (
	"slices"
	"testing"
)

func anchorsNamed(names ...string) []*played {
	fitted := make([]*played, len(names))
	for i, name := range names {
		fitted[i] = &played{result: blockResult{anchor: &Anchor{Name: name}}}
	}
	return fitted
}

func TestScaleReviewsFlagAScaleOutsideItsBandAndAPoorlyFittingAnchor(t *testing.T) {
	cases := []struct {
		scale float64
		z     float64
		want  []string
	}{
		{0.67, 2.5, nil},
		{1.5, -2.5, nil},
		{0.669, 0, []string{"scale fit: s = 0.669, outside 0.67 to 1.5; read the games before publishing"}},
		{1.501, 0, []string{"scale fit: s = 1.501, outside 0.67 to 1.5; read the games before publishing"}},
		{1, 2.51, []string{"B: scale-fit z = +2.51, beyond ±2.5; read the games before publishing"}},
		{1, -2.51, []string{"B: scale-fit z = -2.51, beyond ±2.5; read the games before publishing"}},
	}
	for _, c := range cases {
		got := scaleReviews(anchorsNamed("A", "B"), scaleFit{scale: c.scale, z: []float64{0, c.z}}, nil)
		if !slices.Equal(got, c.want) {
			t.Errorf("s %g, z %g: reviews %q, want %q", c.scale, c.z, got, c.want)
		}
	}
}

func TestScaleReviewsSayWhenTheFitCouldNotBeChecked(t *testing.T) {
	got := scaleReviews(anchorsNamed("A"), scaleFit{}, errTooFewRatings)
	want := []string{"scale fit: " + errTooFewRatings.Error() + "; the anchors' fit to one logistic curve is unchecked"}
	if !slices.Equal(got, want) {
		t.Errorf("reviews %q, want %q", got, want)
	}
}
