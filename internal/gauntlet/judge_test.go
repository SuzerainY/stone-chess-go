package gauntlet

import (
	"strings"
	"testing"
)

func judgedWith(t *testing.T, s stream, rulings map[int]ruling) blockResult {
	t.Helper()
	b, err := readBlock(strings.NewReader(s.text(t)))
	if err != nil {
		t.Fatalf("readBlock: %v", err)
	}
	return judgeBlock(&b, "Stone", &Anchor{Name: "A", Rating: 1800, Margin: 20}, rulings)
}

func judged(t *testing.T, s stream) blockResult {
	t.Helper()
	return judgedWith(t, s, nil)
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
	if !res.valid() || res.pairs != counts || res.games != 28 || res.draws != 1+1 {
		t.Errorf("judged %+v, problems %q; want pairs %v, 28 games, 2 draws", res.pairs, res.problems, counts)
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

func TestJudgeBlockChargesAnAbnormalEndingStoneWonToTheAnchor(t *testing.T) {
	s := validStream("A", penta{0, 0, 100, 0, 0})
	fault(&s.games[1], "0-1", "time_forfeit")
	res := judged(t, s)
	if !res.valid() || len(res.stoneFaults) != 0 || len(res.anchorFaults) != 1 ||
		res.anchorFaults[0].basis != chargedByFastchess || res.pairs != (penta{0, 0, 99, 0, 1}) {
		t.Errorf("valid %t, Stone faults %d, anchor faults %+v, pairs %v, problems %q; want one automatic anchor"+
			" fault that keeps the win", res.valid(), len(res.stoneFaults), res.anchorFaults, res.pairs, res.problems)
	}
}

func TestJudgeBlockChargesAnAbnormalEndingStoneLostOrDrewToStone(t *testing.T) {
	for _, c := range []struct{ result, termination string }{
		{"0-1", "illegal_move"}, {"1/2-1/2", "stall"}, {"1/2-1/2", "adjudication"},
	} {
		s := validStream("A", penta{0, 0, 3, 0, 0})
		fault(&s.games[0], c.result, c.termination)
		res := judged(t, s)
		if res.valid() || len(res.stoneFaults) != 1 || len(res.anchorFaults) != 0 ||
			!hasProblem(&res, "Stone fault in game 1") {
			t.Errorf("%s %s: Stone faults %d, anchor faults %d, problems %q; want one Stone fault", c.result,
				c.termination, len(res.stoneFaults), len(res.anchorFaults), res.problems)
		}
	}
}

func TestJudgeBlockKeepsTheScoreOfAStoneFaultRecordedAsTheAnchors(t *testing.T) {
	s := validStream("A", penta{0, 0, 100, 0, 0})
	fault(&s.games[0], "1/2-1/2", "disconnect")
	res := judgedWith(t, s, map[int]ruling{1: {line: 2, cause: causeAnchor, reason: "A disconnected"}})
	if !res.valid() || len(res.anchorFaults) != 1 ||
		res.anchorFaults[0].basis != "recorded in faults.tsv line 2: A disconnected" ||
		res.pairs != (penta{0, 1, 99, 0, 0}) {
		t.Errorf("valid %t, anchor faults %+v, pairs %v, problems %q; want a valid block that keeps the draw",
			res.valid(), res.anchorFaults, res.pairs, res.problems)
	}
}

func TestJudgeBlockAsksToReplayOnlyABlockWithAFaultOutsideStone(t *testing.T) {
	s := validStream("A", penta{0, 0, 3, 0, 0})
	fault(&s.games[3], "1/2-1/2", "disconnect")
	res := judgedWith(t, s, map[int]ruling{4: {line: 3, cause: causeExternal, reason: "machine slept"}})
	want := "faults.tsv line 3: machine slept; replay only this block"
	if res.valid() || len(res.anchorFaults) != 0 || !hasProblem(&res, want) {
		t.Errorf("problems %q, want an invalid block and %q", res.problems, want)
	}
}

func TestJudgeBlockRefusesARecordOfAGameThatIsNoStoneFault(t *testing.T) {
	anchorLost := validStream("A", penta{0, 0, 3, 0, 0})
	fault(&anchorLost.games[1], "0-1", "time_forfeit")
	normal := validStream("A", penta{0, 0, 3, 0, 0})
	for name, s := range map[string]stream{"normal": normal, "anchor lost": anchorLost} {
		res := judgedWith(t, s, map[int]ruling{2: {3, causeExternal, "why"}})
		if want := "faults.tsv line 3 names game 2, which is no Stone fault"; res.valid() || !hasProblem(&res, want) {
			t.Errorf("%s: problems %q, want %q", name, res.problems, want)
		}
	}
}

func TestJudgeBlockAllowsAnchorFaultsUpToOnePercentRecordedOrNot(t *testing.T) {
	for _, c := range []struct {
		pairs, automatic, recorded int
		valid                      bool
	}{
		{100, 2, 0, true},
		{100, 3, 0, false},
		{100, 1, 1, true},
		{100, 2, 1, false},
		{125, 2, 0, true},
		{125, 3, 0, false},
		{200, 4, 0, true},
		{200, 3, 2, false},
	} {
		s := validStream("A", penta{0, 0, c.pairs, 0, 0})
		rulings := map[int]ruling{}
		for i := range c.automatic {
			fault(&s.games[2*i], "1-0", "time_forfeit")
		}
		for i := range c.recorded {
			game := 2 * (c.automatic + i)
			fault(&s.games[game], "1/2-1/2", "stall")
			rulings[game+1] = ruling{line: i + 2, cause: causeAnchor, reason: "A stalled"}
		}
		if res := judgedWith(t, s, rulings); res.valid() != c.valid || len(res.anchorFaults) != c.automatic+c.recorded {
			t.Errorf("%+v: valid %t, anchor faults %d; problems %q", c, res.valid(), len(res.anchorFaults),
				res.problems)
		}
	}
}
