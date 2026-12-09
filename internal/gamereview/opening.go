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
	openingPlies = 6
	rollupPlies  = 2
)

var colourNames = [chess.NumColors + 1]string{chess.White: "w", chess.Black: "b"}

func openingKey(r *review, plies int) string {
	if !r.known() {
		return ""
	}
	sans := make([]string, 0, plies+1)
	sans = append(sans, colourNames[r.stone])
	for i := range min(plies, len(r.moves)) {
		sans = append(sans, r.moves[i].san)
	}
	return strings.Join(sans, " ")
}

func openingSummary(s *table, reviews []review) {
	for _, level := range []struct {
		section string
		plies   int
	}{{"opening6", openingPlies}, {"opening2", rollupPlies}} {
		groups := map[string]*tally{}
		for i := range reviews {
			r := &reviews[i]
			if !r.known() {
				continue
			}
			key := openingKey(r, level.plies)
			if groups[key] == nil {
				groups[key] = &tally{}
			}
			groups[key].add(r.result())
		}
		openingRows(s, level.section, groups)
	}
}

func openingRows(s *table, section string, groups map[string]*tally) {
	keys := slices.SortedFunc(maps.Keys(groups), func(a, b string) int {
		return cmp.Or(cmp.Compare(groups[b].games(), groups[a].games()), cmp.Compare(a, b))
	})
	for _, key := range keys {
		t := groups[key]
		if t.games() == 0 {
			continue
		}
		s.add(section, key, "games", strconv.Itoa(t.games()))
		s.add(section, key, "score_pct", fixed(percentBase*t.score(), decimals))
	}
}
