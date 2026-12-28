package gamereview

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func ratedReview(event, elo, diff string) review {
	tags := map[string]string{eventTag: event, "WhiteElo": elo, "WhiteRatingDiff": diff}
	return review{stone: chess.White, tags: tags}
}

func TestRatingAfterFallsBackToTheNextRatedGameOfTheSameSpeed(t *testing.T) {
	reviews := []review{
		ratedReview("rated blitz game", "1500", "+8"),
		ratedReview("rated blitz game", "1508", ""),
		ratedReview("rated rapid game", "1700", "+5"),
		ratedReview("casual blitz game", "1490", ""),
		ratedReview("rated blitz game", "1497", "-6"),
		ratedReview("rated rapid game", "1705", ""),
	}
	fillRatingsAfter(reviews)
	var got []string
	for i := range reviews {
		got = append(got, reviews[i].ratingAfter)
	}
	if want := []string{"1508", "1497", "1705", "", "1491", ""}; !slices.Equal(got, want) {
		t.Errorf("ratings after = %q, want %q", got, want)
	}
}

func TestRatingSummaryReportsTheLatestRatingPerSpeed(t *testing.T) {
	reviews := []review{
		ratedReview("rated blitz game", "1500", "+8"),
		ratedReview("rated rapid game", "1700", ""),
		ratedReview("casual bullet game", "1400", "+3"),
	}
	fillRatingsAfter(reviews)
	var s table
	ratingSummary(&s, reviews)
	want := [][]string{{"rating", "blitz", "latest", "1508"}, {"rating", "rapid", "latest", "1700"}}
	if !slices.EqualFunc(s.rows, want, slices.Equal) {
		t.Errorf("rows = %q, want %q", s.rows, want)
	}
}
