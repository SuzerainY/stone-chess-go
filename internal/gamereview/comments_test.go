package gamereview

import (
	"errors"
	"testing"
	"time"
)

func TestParseClockReadsHoursMinutesAndSeconds(t *testing.T) {
	cases := []struct {
		text string
		want time.Duration
	}{
		{"0:03:00", 3 * time.Minute},
		{"1:02:03", time.Hour + 2*time.Minute + 3*time.Second},
		{"0:00:05.3", 5300 * time.Millisecond},
		{"0:00:00", 0},
	}
	for _, c := range cases {
		if got, err := parseClock(c.text); err != nil || got != c.want {
			t.Errorf("parseClock(%q) = %v, %v; want %v", c.text, got, err, c.want)
		}
	}
}

func TestParseClockRejectsOtherForms(t *testing.T) {
	for _, text := range []string{"3:00", "a:00:00", "0:00:-1", "0:00:x", "0:00:Inf", "", "0:300:00"} {
		if _, err := parseClock(text); !errors.Is(err, errClock) {
			t.Errorf("parseClock(%q) = %v, want errClock", text, err)
		}
	}
}

func TestParseEvalReadsPawnsAndMates(t *testing.T) {
	cases := []struct {
		text string
		want stoneEval
	}{
		{"0.10,7", stoneEval{score: score{cp: 10}, depth: 7}},
		{"-1.50,12", stoneEval{score: score{cp: -150}, depth: 12}},
		{"12.34,5", stoneEval{score: score{cp: scoreClamp}, depth: 5}},
		{"-99.00,5", stoneEval{score: score{cp: -scoreClamp}, depth: 5}},
		{"#3,9", stoneEval{score: score{cp: scoreClamp, mate: 3, isMate: true}, depth: 9}},
		{"#-2,4", stoneEval{score: score{cp: -scoreClamp, mate: -2, isMate: true}, depth: 4}},
	}
	for _, c := range cases {
		if got, err := parseEval(c.text); err != nil || got != c.want {
			t.Errorf("parseEval(%q) = %+v, %v; want %+v", c.text, got, err, c.want)
		}
	}
}

func TestParseEvalRejectsOtherForms(t *testing.T) {
	for _, text := range []string{"0.1", "x,3", "#x,1", "0.1,-1", "NaN,1", "Inf,1", "0.1,x", ""} {
		if _, err := parseEval(text); !errors.Is(err, errEval) {
			t.Errorf("parseEval(%q) = %v, want errEval", text, err)
		}
	}
}

func TestCommandFindsItsCommandAmongOthers(t *testing.T) {
	comments := []string{"a remark", "[%clk 0:01:00] [%eval 0.25,6]"}
	if got, ok := command(comments, evalCommand); !ok || got != "0.25,6" {
		t.Errorf("command(eval) = %q, %t; want 0.25,6", got, ok)
	}
	if got, ok := command(comments, clockCommand); !ok || got != "0:01:00" {
		t.Errorf("command(clk) = %q, %t; want 0:01:00", got, ok)
	}
	if _, ok := command([]string{"[%clk 0:01:00"}, clockCommand); ok {
		t.Error("an unclosed command was read")
	}
}

func TestBlackEvalsAreTurnedToStonesSide(t *testing.T) {
	e := stoneEval{score: mateScore(-2), depth: 3}
	got := povEval(e, 1)
	if want := (stoneEval{score: score{cp: scoreClamp, mate: 2, isMate: true}, depth: 3}); got != want {
		t.Errorf("povEval = %+v, want %+v", got, want)
	}
}
