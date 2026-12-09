package gamereview

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	allGroup       = "all"
	decimals       = 1
	per100Decimals = 2
	per100         = 100
	medianFraction = 0.5
	tenthFraction  = 0.1
)

var summaryHeader = []string{"section", "group", "metric", "value"}

var clockMoves = []int{20, 40, 60}

type summaryPart func(s *table, reviews []review)

var summaryParts = []summaryPart{scoreSummary, ratingSummary, endSummary, depthSummary, clockSummary, openingSummary}

func summaryTable(reviews []review, flags []flag) table {
	s := table{name: summaryFile, header: summaryHeader}
	for _, part := range summaryParts {
		part(&s, reviews)
	}
	flagSummary(&s, reviews, flags)
	return s
}

func scoreSummary(s *table, reviews []review) {
	groups := map[string]*tally{}
	for i := range reviews {
		r := &reviews[i]
		if !r.known() {
			continue
		}
		for _, g := range []string{allGroup, colourNames[r.stone], r.timeControl.text, opponentKind(r)} {
			if groups[g] == nil {
				groups[g] = &tally{}
			}
			groups[g].add(r.result())
		}
	}
	for _, g := range scoreOrder(reviews) {
		if t, ok := groups[g]; ok {
			scoreRows(s, g, t)
		}
	}
}

func scoreOrder(reviews []review) []string {
	order := []string{allGroup, colourNames[chess.White], colourNames[chess.Black]}
	for _, tc := range timeControlOrder(reviews) {
		order = append(order, tc.text)
	}
	return append(order, botOpponent, humanOpponent)
}

func scoreRows(s *table, group string, t *tally) {
	if t.games() == 0 {
		return
	}
	s.add("score", group, "games", strconv.Itoa(t.games()))
	s.add("score", group, "wins", strconv.Itoa(t.wins))
	s.add("score", group, "draws", strconv.Itoa(t.draws))
	s.add("score", group, "losses", strconv.Itoa(t.losses))
	s.add("score", group, "score_pct", fixed(percentBase*t.score(), decimals))
	elo, margin, ok := t.elo()
	if ok {
		s.add("score", group, "elo", fixed(elo, 0))
		s.add("score", group, "elo_err95", fixed(margin, 0))
	}
}

func ratingSummary(s *table, reviews []review) {
	first, last := map[string]string{}, map[string]string{}
	var order []string
	for i := range reviews {
		r := &reviews[i]
		speed := speedOf(r.tags[eventTag])
		if !r.known() || ratedText(r.tags[eventTag]) != rated || speed == "" {
			continue
		}
		if _, seen := first[speed]; !seen {
			first[speed] = r.tags[eloTags[r.stone]]
			order = append(order, speed)
		}
		last[speed] = ratingAfter(r.tags, r.stone)
	}
	for _, speed := range order {
		s.add("rating", speed, "first_before", first[speed])
		s.add("rating", speed, "last_after", last[speed])
	}
}

func speedOf(event string) string {
	words := strings.Fields(event)
	if len(words) < 2 {
		return ""
	}
	return words[1]
}

func endSummary(s *table, reviews []review) {
	counts := map[string]int{}
	for i := range reviews {
		counts[reviews[i].end]++
	}
	for _, end := range slices.Sorted(maps.Keys(counts)) {
		s.add("ends", end, "games", strconv.Itoa(counts[end]))
	}
}

func flagSummary(s *table, reviews []review, flags []flag) {
	stoneMoves := 0
	for i := range reviews {
		stoneMoves += reviews[i].stoneMoveCount()
	}
	counts := map[string]int{}
	for _, f := range flags {
		counts[f.check]++
	}
	for _, check := range slices.Sorted(maps.Keys(counts)) {
		s.add("flags", check, "count", strconv.Itoa(counts[check]))
		if stoneMoves > 0 {
			rate := per100 * float64(counts[check]) / float64(stoneMoves)
			s.add("flags", check, "per100_stone_moves", fixed(rate, per100Decimals))
		}
	}
}

func fixed(x float64, places int) string {
	return strconv.FormatFloat(x, 'f', places, 64)
}

func timeControlOrder(reviews []review) []timeControl {
	seen := map[string]timeControl{}
	for i := range reviews {
		seen[reviews[i].timeControl.text] = reviews[i].timeControl
	}
	return slices.SortedFunc(maps.Values(seen), func(a, b timeControl) int {
		return cmp.Or(cmp.Compare(a.base, b.base), cmp.Compare(a.increment, b.increment))
	})
}
