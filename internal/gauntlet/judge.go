package gauntlet

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const (
	completedEnding       = "completed"
	normalTermination     = "normal"
	drawResult            = "1/2-1/2"
	winHalfPoints         = 2
	maxAnchorFaultPercent = 1
	percent               = 100
	chargedByFastchess    = "charged to the anchor by fastchess, Stone scored the win"
)

type blockResult struct {
	anchor       *Anchor
	pairs        penta
	games        int
	draws        int
	stoneFaults  []*game
	unexplained  int
	anchorFaults []anchorFault
	openings     map[int]string
	problems     []string
}

type anchorFault struct {
	game  *game
	basis string
}

type pairing struct {
	stone  string
	anchor string
}

func judgeBlock(b *block, stone string, a *Anchor, rulings map[int]ruling) blockResult {
	res := blockResult{anchor: a, openings: map[int]string{}}
	res.checkComplete(b)
	who := pairing{stone: stone, anchor: a.Name}
	for _, pair := range rounds(b.finished()) {
		if problem := who.check(pair); problem != "" {
			res.problems = append(res.problems, problem)
			continue
		}
		res.score(who, pair)
	}
	res.rule(rulings)
	res.checkAnchorFaults()
	return res
}

func (res *blockResult) checkComplete(b *block) {
	if b.ending != completedEnding {
		res.problems = append(res.problems, fmt.Sprintf("the block ended with %q, want %q", b.ending, completedEnding))
	}
	if n := len(b.finished()); n != b.total || n == 0 {
		res.problems = append(res.problems, fmt.Sprintf("%d of %d games finished", n, b.total))
	}
}

func rounds(games []*game) [][]*game {
	byRound := map[int][]*game{}
	for _, g := range games {
		byRound[g.round] = append(byRound[g.round], g)
	}
	keys := make([]int, 0, len(byRound))
	for r := range byRound {
		keys = append(keys, r)
	}
	slices.Sort(keys)
	pairs := make([][]*game, 0, len(keys))
	for _, r := range keys {
		pairs = append(pairs, byRound[r])
	}
	return pairs
}

func (who pairing) check(pair []*game) string {
	first := pair[0]
	switch {
	case len(pair) != gamesPerPair:
		return fmt.Sprintf("round %d has %d finished games, want %d", first.round, len(pair), gamesPerPair)
	case !who.plays(first):
		return fmt.Sprintf("round %d is %s vs %s, want %s and %s", first.round, first.white, first.black,
			who.stone, who.anchor)
	case pair[1].white != first.black || pair[1].black != first.white:
		return fmt.Sprintf("round %d does not swap colours", first.round)
	case openingKey(pair[1]) != openingKey(first):
		return fmt.Sprintf("round %d plays two openings", first.round)
	}
	return ""
}

func (who pairing) plays(g *game) bool {
	return (g.white == who.stone && g.black == who.anchor) || (g.white == who.anchor && g.black == who.stone)
}

func openingKey(g *game) string {
	return g.startFEN + " moves " + strings.Join(g.opening, " ")
}

func (res *blockResult) score(who pairing, pair []*game) {
	halfPoints := 0
	for _, g := range pair {
		stoneHalves := stoneHalfPoints(g, who.stone)
		halfPoints += stoneHalves
		res.games++
		if g.result == drawResult {
			res.draws++
		}
		if g.termination != normalTermination {
			res.chargeFault(g, stoneHalves)
		}
	}
	res.pairs[halfPoints]++
	res.openings[pair[0].round] = openingKey(pair[0])
}

func stoneHalfPoints(g *game, stone string) int {
	white := whiteHalfPoints[g.result]
	if g.white == stone {
		return white
	}
	return winHalfPoints - white
}

func (res *blockResult) chargeFault(g *game, stoneHalves int) {
	if stoneHalves == winHalfPoints {
		res.anchorFaults = append(res.anchorFaults, anchorFault{game: g, basis: chargedByFastchess})
		return
	}
	res.stoneFaults = append(res.stoneFaults, g)
}

func (res *blockResult) rule(rulings map[int]ruling) {
	faulted := map[int]bool{}
	for _, g := range res.stoneFaults {
		faulted[g.id] = true
		res.charge(g, rulings[g.id])
	}
	for _, id := range slices.Sorted(maps.Keys(rulings)) {
		if !faulted[id] {
			res.problems = append(res.problems, fmt.Sprintf("%s line %d names game %d, which is no Stone fault",
				FaultsFile, rulings[id].line, id))
		}
	}
}

func (res *blockResult) charge(g *game, r ruling) {
	switch r.cause {
	case causeStone:
		res.unexplained++
		res.problems = append(res.problems, fmt.Sprintf("Stone fault in %s; fix Stone and rerun every block,"+
			" unless %s records that the anchor or something outside Stone caused it", describeGame(g), FaultsFile))
	case causeAnchor:
		res.anchorFaults = append(res.anchorFaults, anchorFault{
			game:  g,
			basis: fmt.Sprintf("recorded in %s line %d: %s", FaultsFile, r.line, r.reason),
		})
	case causeExternal:
		res.problems = append(res.problems, fmt.Sprintf("fault outside Stone in %s, recorded in %s line %d: %s;"+
			" replay only this block", describeGame(g), FaultsFile, r.line, r.reason))
	}
}

func (res *blockResult) checkAnchorFaults() {
	if len(res.anchorFaults)*percent > res.games*maxAnchorFaultPercent {
		res.problems = append(res.problems, fmt.Sprintf("%d anchor faults in %d games, more than %d%%",
			len(res.anchorFaults), res.games, maxAnchorFaultPercent))
	}
}

func describeGame(g *game) string {
	return fmt.Sprintf("game %d (round %d), %s vs %s from %s: %s, %s, %s", g.id, g.round, g.white, g.black,
		openingKey(g), g.result, g.termination, g.reason)
}

func (res *blockResult) hasFaults() bool {
	return len(res.stoneFaults)+len(res.anchorFaults) > 0
}

func (res *blockResult) valid() bool {
	return len(res.problems) == 0
}
