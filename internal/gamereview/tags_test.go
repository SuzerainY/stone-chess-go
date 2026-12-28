package gamereview

import (
	"errors"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func colourOf(n int) chess.Color {
	return chess.Color(n)
}

func TestParseTimeControlReadsBaseAndIncrement(t *testing.T) {
	tc, err := parseTimeControl("180+2")
	want := timeControl{text: "180+2", base: 3 * time.Minute, increment: 2 * time.Second}
	if err != nil || tc != want {
		t.Errorf("parseTimeControl = %+v, %v; want %+v", tc, err, want)
	}
	for _, text := range []string{"-", "180", "180+", "+2", "a+2", "180+-1"} {
		if _, err := parseTimeControl(text); !errors.Is(err, errTimeControl) {
			t.Errorf("parseTimeControl(%q) = %v, want errTimeControl", text, err)
		}
	}
}

func TestRatingAfterAddsTheRatingDiff(t *testing.T) {
	tags := map[string]string{"WhiteElo": "1500", "WhiteRatingDiff": "+8", "BlackElo": "1600", "BlackRatingDiff": "-12"}
	if got := ratingAfter(tags, chess.White); got != "1508" {
		t.Errorf("White after = %q, want 1508", got)
	}
	if got := ratingAfter(tags, chess.Black); got != "1588" {
		t.Errorf("Black after = %q, want 1588", got)
	}
	if got := ratingAfter(map[string]string{"WhiteElo": "1500"}, chess.White); got != "" {
		t.Errorf("after without a diff = %q, want empty", got)
	}
	if got := ratingAfter(tags, unknownColour); got != "" {
		t.Errorf("after for an unknown colour = %q, want empty", got)
	}
}

func TestRatedTextReadsTheEventsFirstWord(t *testing.T) {
	cases := map[string]string{"rated blitz game": rated, "casual rapid game": casual, "Open tournament": "", "": ""}
	for event, want := range cases {
		if got := ratedText(event); got != want {
			t.Errorf("ratedText(%q) = %q, want %q", event, got, want)
		}
	}
}
