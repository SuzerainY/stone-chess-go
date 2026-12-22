package residuals

import (
	"errors"
	"testing"
)

func TestAPatternSetHoldsEveryPattern(t *testing.T) {
	for p := range NumPatterns {
		if !PatternSet(0).with(p).Has(p) || PatternSet(0).with(p).with(p) != PatternSet(0).with(p) {
			t.Errorf("%v does not fit in a pattern set", p)
		}
	}
}

func TestPatternSetsParseBackFromTheirNames(t *testing.T) {
	for _, s := range []PatternSet{
		everyPattern,
		PatternSet(0).with(Isolated).with(Backward).with(Doubled),
		PatternSet(0).with(RookOpen).with(RookHalfOpen),
		PatternSet(0).with(RookHalfOpen),
	} {
		if got, err := ParsePatternSet(s.String()); err != nil || got != s {
			t.Errorf("%q parses as %v, %v", s.String(), got, err)
		}
	}
}

func TestParsePatternSetIgnoresTheOrderOfNames(t *testing.T) {
	a, errA := ParsePatternSet("rook-half-open,rook-open")
	b, errB := ParsePatternSet("rook-open,rook-half-open")
	if errA != nil || errB != nil || a != b {
		t.Fatalf("%v, %v and %v, %v", a, errA, b, errB)
	}
}

func TestParsePatternSetRefusesABadList(t *testing.T) {
	cases := []struct {
		list string
		want error
	}{
		{"", errNoPatterns},
		{"passed", errUnknownPattern},
		{"rook-open,", errUnknownPattern},
		{"rook-open rook-half-open", errUnknownPattern},
		{"doubled,isolated,doubled", errRepeatedPattern},
	}
	for _, c := range cases {
		if _, err := ParsePatternSet(c.list); !errors.Is(err, c.want) {
			t.Errorf("%q: err = %v, want %v", c.list, err, c.want)
		}
	}
}

func FuzzParsePatternSet(f *testing.F) {
	f.Add("isolated,backward,doubled")
	f.Add("rook-open,rook-half-open")
	f.Add(",")
	f.Fuzz(func(t *testing.T, list string) {
		s, err := ParsePatternSet(list)
		if err != nil {
			return
		}
		if again, err := ParsePatternSet(s.String()); err != nil || again != s {
			t.Fatalf("%q parses as %v, whose name %q parses as %v, %v", list, s, s.String(), again, err)
		}
	})
}
