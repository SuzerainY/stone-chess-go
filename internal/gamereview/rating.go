package gamereview

import (
	"cmp"
	"slices"
	"strings"
)

func speedOf(event string) string {
	words := strings.Fields(event)
	if len(words) < 2 {
		return ""
	}
	return words[1]
}

func ratedSpeed(r *review) (string, bool) {
	speed := speedOf(r.tags[eventTag])
	return speed, r.known() && ratedText(r.tags[eventTag]) == rated && speed != ""
}

func fillRatingsAfter(reviews []review) {
	nextBefore := map[string]string{}
	for i := range slices.Backward(reviews) {
		r := &reviews[i]
		speed, ok := ratedSpeed(r)
		if !ok {
			continue
		}
		r.ratingAfter = cmp.Or(ratingAfter(r.tags, r.stone), nextBefore[speed])
		nextBefore[speed] = r.tags[eloTags[r.stone]]
	}
}

func ratingSummary(s *table, reviews []review) {
	latest := map[string]string{}
	var order []string
	for i := range reviews {
		r := &reviews[i]
		speed, ok := ratedSpeed(r)
		if !ok {
			continue
		}
		if _, seen := latest[speed]; !seen {
			order = append(order, speed)
		}
		latest[speed] = cmp.Or(r.ratingAfter, r.tags[eloTags[r.stone]])
	}
	for _, speed := range order {
		s.add("rating", speed, "latest", latest[speed])
	}
}
