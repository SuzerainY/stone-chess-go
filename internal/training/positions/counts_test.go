package positions

import "testing"

func TestTheCountsTextNamesEveryCount(t *testing.T) {
	c := Counts{
		Games: 12, Unfinished: 1, Verdicts: [NumVerdicts]int{1, 2, 3, 4, 5, 6}, Repeated: 7, Kept: [NumSets]int{8, 9},
	}
	want := "games 12\nunfinished 1\nin-check 1\ncapture-or-promotion 2\nhalfmove-clock 3\nmate-score 4\n" +
		"bare-king 5\npassed 6\nrepeated 7\ntrain 8\nheld-out 9\n"
	if got := c.Text(); got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}
