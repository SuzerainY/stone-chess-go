package positiontypes

import (
	"slices"
	"strings"
	"testing"
)

func TestANumbersLimitsAreWrittenAsTheRuleStatesThem(t *testing.T) {
	cases := []struct {
		n    Number
		want string
	}{
		{Number{"men", 28, 8, NoMax}, "men 28 (at least 8)"},
		{Number{"legal moves", 9, NoMin, 12}, "legal moves 9 (at most 12)"},
		{Number{"phase", 24, 17, 24}, "phase 24 (17 to 24)"},
		{Number{"pawns", 0, 0, 0}, "pawns 0 (exactly 0)"},
		{Number{"pawns, own less the other side's", -1, -1, 1}, "pawns, own less the other side's -1 (-1 to 1)"},
	}
	for _, c := range cases {
		if got := c.n.Text(); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}

func TestATypesProofIsWrittenAfterItsNameWithEachSideNamed(t *testing.T) {
	var tagger Tagger
	a := tagger.Answer(sampleFEN, true)
	var b strings.Builder
	if err := writeText(&b, &a, nil); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(b.String(), "\n")
	want := "  isolated-queen-pawn: phase 24 (at least 9) | black: own d-pawns 1 (at least 1); " +
		"own pawns on files c and e 0 (exactly 0); pawn d5"
	if !slices.Contains(lines, want) {
		t.Errorf("no line %q in\n%q", want, lines)
	}
}
