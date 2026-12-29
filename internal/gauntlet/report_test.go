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

func TestBandLineCountsThePlayedAnchorsFrom100To350OnEachSideAndNamesTheShortSide(t *testing.T) {
	cases := []struct {
		ratings []float64
		want    string
	}{
		{[]float64{2100, 2350, 1900, 1650}, "2 above, 2 below; neither side is short of 2"},
		{[]float64{2099, 2351, 1901, 1649}, "0 above, 0 below; both sides are short of 2"},
		{[]float64{2100, 2350, 1900, 2000}, "2 above, 1 below; the side below is short of 2"},
		{[]float64{2100, 1900, 1650, 2400}, "1 above, 2 below; the side above is short of 2"},
	}
	for _, c := range cases {
		samples := make([]sample, len(c.ratings))
		for i, r := range c.ratings {
			samples[i] = sample{rating: r}
		}
		want := "played anchors rated 100 to 350 from the estimate: " + c.want
		if got := bandLine(samples, 2000); got != want {
			t.Errorf("ratings %v around 2000: %q, want %q", c.ratings, got, want)
		}
	}
}
