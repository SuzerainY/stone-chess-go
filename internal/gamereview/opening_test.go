package gamereview

import (
	"slices"
	"testing"
)

func TestOpeningRowsListTheMostPlayedKeyFirst(t *testing.T) {
	var s table
	openingRows(&s, "opening2", map[string]*tally{
		"w e4 c5": {wins: 1}, "w e4 e5": {wins: 2, losses: 1}, "w d4 d5": {draws: 1},
	})
	var keys []string
	for _, row := range s.rows {
		if row[2] == "games" {
			keys = append(keys, row[1])
		}
	}
	if want := []string{"w e4 e5", "w d4 d5", "w e4 c5"}; !slices.Equal(keys, want) {
		t.Errorf("keys in order %q, want %q", keys, want)
	}
}
