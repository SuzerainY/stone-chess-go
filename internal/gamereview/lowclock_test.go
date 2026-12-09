package gamereview

import (
	"slices"
	"testing"
	"time"
)

func TestLowClockLineIsATenthOfTheBaseAndUnderFiveIncrements(t *testing.T) {
	cases := []struct {
		base, increment time.Duration
		want            time.Duration
	}{
		{3 * time.Minute, 2 * time.Second, 10 * time.Second},
		{time.Minute, 2 * time.Second, 6 * time.Second},
		{3 * time.Minute, 10 * time.Second, 18 * time.Second},
		{5 * time.Minute, 0, 30 * time.Second},
	}
	for _, c := range cases {
		tc := timeControl{base: c.base, increment: c.increment}
		if got := tc.lowClockLine(); got != c.want {
			t.Errorf("lowClockLine(%v+%v) = %v, want %v", c.base, c.increment, got, c.want)
		}
	}
}

func clockedReview(tc timeControl, clocks ...time.Duration) review {
	turns := make([]turn, len(clocks))
	for i, clock := range clocks {
		turns[i] = turn{clock: clock}
	}
	r := oracleReview(drawn, turns...)
	r.timeControl = tc
	return r
}

func TestLowClockColumnsMarkStoneMovesBelowTheLine(t *testing.T) {
	r := clockedReview(timeControl{base: 3 * time.Minute, increment: 2 * time.Second},
		10*time.Second, 10*time.Second-time.Millisecond, 5*time.Second)
	var cells []string
	for i := range r.moves {
		cells = append(cells, lowClockCell(&r, &r.moves[i])...)
	}
	if want := []string{"0", "", "1", "", "1", ""}; !slices.Equal(cells, want) {
		t.Errorf("low_clock cells %q, want %q", cells, want)
	}
	if got := firstLowClockCell(&r); !slices.Equal(got, []string{"3"}) {
		t.Errorf("low_clock_ply = %q, want 3", got)
	}
	calm := clockedReview(timeControl{base: 5 * time.Minute}, 30*time.Second)
	if got := firstLowClockCell(&calm); !slices.Equal(got, []string{""}) {
		t.Errorf("low_clock_ply without a low clock = %q, want empty", got)
	}
}

func TestLowClockSummaryCountsMovesAndLossesPerTimeControl(t *testing.T) {
	blitz := timeControl{text: "180+2", base: 3 * time.Minute, increment: 2 * time.Second}
	r := oracleReview(drawn,
		turn{before: cp(0), after: cp(-300), clock: 5 * time.Second},
		turn{before: cp(0), after: cp(-150), clock: 5 * time.Second},
		turn{before: cp(0), after: cp(-300), clock: time.Minute},
		turn{clock: 5 * time.Second},
	)
	r.timeControl = blitz
	var s table
	lowClockSummary(&s, []review{r})
	want := [][]string{
		{"low_clock", "180+2", "stone_moves", "4"},
		{"low_clock", "180+2", "low_clock_moves", "3"},
		{"low_clock", "180+2", "low_clock_pct", "75.0"},
		{"low_clock", "180+2", "low_clock_mistakes", "1"},
		{"low_clock", "180+2", "low_clock_blunders", "1"},
	}
	if !slices.EqualFunc(s.rows, want, slices.Equal) {
		t.Errorf("rows = %q, want %q", s.rows, want)
	}
}
