package typeexamples

import (
	"strconv"
	"strings"
)

const boardFields = 2

type Shared struct {
	What   string   `json:"what"`
	Boards []string `json:"boards"`
}

func SharedGames(boards []Board) []Shared {
	return sharedBy(boards, func(c *Candidate) string { return strconv.FormatUint(c.Game, 10) })
}

func SharedPositions(boards []Board) []Shared {
	return sharedBy(boards, func(c *Candidate) string {
		return strings.Join(strings.Fields(c.FEN)[:boardFields], " ")
	})
}

func sharedBy(boards []Board, what func(*Candidate) string) []Shared {
	byWhat := map[string][]string{}
	var order []string
	for i := range boards {
		b := &boards[i]
		if len(b.Candidates) == 0 {
			continue
		}
		w := what(&b.Candidates[b.Chosen])
		if byWhat[w] == nil {
			order = append(order, w)
		}
		byWhat[w] = append(byWhat[w], b.Tag.String()+" "+b.Role.String())
	}
	shared := []Shared{}
	for _, w := range order {
		if len(byWhat[w]) > 1 {
			shared = append(shared, Shared{w, byWhat[w]})
		}
	}
	return shared
}
