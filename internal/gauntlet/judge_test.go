package gauntlet

import (
	"strings"
	"testing"
)

func judged(t *testing.T, s stream) blockResult {
	t.Helper()
	b, err := readBlock(strings.NewReader(s.text(t)))
	if err != nil {
		t.Fatalf("readBlock: %v", err)
	}
	return judgeBlock(&b, "Stone", &Anchor{Name: "A", Rating: 1800, Margin: 20})
}

func hasProblem(res *blockResult, fragment string) bool {
	for _, p := range res.problems {
		if strings.Contains(p, fragment) {
			return true
		}
	}
	return false
}

func TestJudgeBlockCountsPairsFromStonesSide(t *testing.T) {
	counts := penta{3, 1, 4, 1, 5}
	res := judged(t, validStream("A", counts))
	if !res.valid() || res.pairs != counts || res.games != 28 || res.draws != 1+8+1 {
		t.Errorf("judged %+v, problems %q; want pairs %v, 28 games, 10 draws", res.pairs, res.problems, counts)
	}
}

func TestJudgeBlockRefusesAPairThatIsNotTheSameOpeningWithColoursSwapped(t *testing.T) {
	cases := map[string]func(g []playedGame){
		"plays two openings":              func(g []playedGame) { g[1].opening = []string{"a2a3"} },
		"does not swap colours":           func(g []playedGame) { g[1].white, g[1].black = "Stone", "A" },
		"is Stone vs B, want Stone and A": func(g []playedGame) { g[0].black, g[1].white = "B", "B" },
		"has 3 finished games":            func(g []playedGame) { g[2].round = 1 },
	}
	for want, spoil := range cases {
		s := validStream("A", penta{0, 0, 3, 0, 0})
		spoil(s.games)
		if res := judged(t, s); res.valid() || !hasProblem(&res, want) {
			t.Errorf("problems %q, want one containing %q", res.problems, want)
		}
	}
}

func TestJudgeBlockNeedsEveryPlannedGameAndACompletedEnding(t *testing.T) {
	short := validStream("A", penta{0, 0, 2, 0, 0})
	short.extra = 2
	interrupted := validStream("A", penta{0, 0, 2, 0, 0})
	interrupted.ending = "interrupted"
	if res := judged(t, short); !hasProblem(&res, "4 of 6 games finished") {
		t.Errorf("short block problems %q", res.problems)
	}
	if res := judged(t, interrupted); !hasProblem(&res, `ended with "interrupted"`) {
		t.Errorf("interrupted block problems %q", res.problems)
	}
	if res := judged(t, stream{version: testVersion, ending: completedEnding}); !hasProblem(&res, "0 of 0 games") {
		t.Errorf("empty block problems %q", res.problems)
	}
}

func fault(g *playedGame, result, termination string) {
	g.result, g.termination, g.reason = result, termination, termination
}

func TestJudgeBlockChargesAnAbnormalEndingToTheSideThatLost(t *testing.T) {
	s := validStream("A", penta{0, 0, 3, 0, 0})
	fault(&s.games[0], "1-0", "time_forfeit")
	fault(&s.games[3], "0-1", "disconnect")
	res := judged(t, s)
	if len(res.anchorFaults) != 2 || len(res.stoneFaults) != 0 {
		t.Errorf("anchor faults %d, Stone faults %d; want 2 and 0", len(res.anchorFaults), len(res.stoneFaults))
	}
	for _, c := range []struct{ result, termination string }{{"0-1", "illegal_move"}, {"1/2-1/2", "stall"}} {
		s := validStream("A", penta{0, 0, 3, 0, 0})
		fault(&s.games[0], c.result, c.termination)
		if res := judged(t, s); len(res.stoneFaults) != 1 || !hasProblem(&res, "Stone fault in game 1") {
			t.Errorf("%s %s: Stone faults %d, problems %q; want it charged to Stone", c.result, c.termination,
				len(res.stoneFaults), res.problems)
		}
	}
}

func TestJudgeBlockAllowsAnchorFaultsUpToOnePercent(t *testing.T) {
	for faults, valid := range map[int]bool{2: true, 3: false} {
		s := validStream("A", penta{0, 0, 100, 0, 0})
		for i := range faults {
			fault(&s.games[2*i], "1-0", "time_forfeit")
		}
		if res := judged(t, s); res.valid() != valid || len(res.anchorFaults) != faults {
			t.Errorf("%d anchor faults in 200 games: valid %t, want %t; problems %q", faults, res.valid(), valid,
				res.problems)
		}
	}
}
