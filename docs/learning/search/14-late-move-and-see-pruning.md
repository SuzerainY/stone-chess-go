# Lesson 14: Skipping moves: late move pruning and SEE pruning

**The question:** which moves need no search at all?

Written at commit `08949bc`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. From fewer plies to none

[Lesson 13](13-late-move-reductions.md) searched late moves less deeply. Near the leaves, at depths 1 to 4, Stone goes one step further and **skips** some moves outright, without even making them. Two rules decide which:

- **Late move pruning** (LMP) bets that once enough quiet moves have failed at a node, the rest will fail too.
- **SEE pruning** bets that a capture which loses a lot of material by [lesson 4](04-static-exchange-evaluation.md)'s static exchange evaluation won't work this close to the leaves.

Both apply only where a skipped move can do the least harm:

- at a **zero-window node**, never at a PV node;
- when the side to move is **not in check**: every evasion is searched;
- at **depths 1 to 4**;
- once the node's best score is **above −`MateBound`**: a side that is being mated searches every defence until one of them avoids the mate. This also means the first move is always searched, since before it the best score is −`Infinity`.

## 2. The two rules by hand

**Late move pruning.** At depth d, a node searches at most 3 + d² quiet moves:

| Depth | 1 | 2 | 3 | 4 | 5 and deeper |
|---|---|---|---|---|---|
| Quiet moves searched | 4 | 7 | 12 | 19 | all |

The count includes every quiet move searched, the table's move and the killers among them when they are quiet. The package documentation, [doc.go:225-227](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/doc.go#L225-L227), gives the reason for the 3: it covers a quiet table move and two killers, which come first. Once the count is reached, the remaining quiet moves are dropped, except those that **give check**, which are always searched. Captures and promotions don't count and are never dropped by this rule.

**SEE pruning.** At depth d, a capture is skipped when its exchange is worth less than −100 × d, a pawn per ply. Take some captures, each against a square defended once and with nothing else to recapture:

| Capture | Exchange | Depth 1 (−100) | Depth 2 (−200) | Depth 3 (−300) | Depth 4 (−400) |
|---|---|---|---|---|---|
| Knight takes bishop, defended by a pawn | 300 − 300 = 0 | searched | searched | searched | searched |
| Bishop takes pawn, defended by a pawn | 100 − 300 = −200 | skipped | searched | searched | searched |
| Rook takes pawn, defended by a pawn | 100 − 500 = −400 | skipped | skipped | skipped | searched |
| Queen takes pawn, defended by a pawn | 100 − 900 = −800 | skipped | skipped | skipped | skipped |

A capture that gives check, directly or by uncovering a check, is never skipped. A capture worth exactly the floor, like the rook at depth 4, is searched: the rule skips only those *below* it.

## 3. The code

The move loop of [lesson 9](09-principal-variation-search.md) asks for the skips after every move it searches, [negamax.go:104-107](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L104-L107):

```go
		rules.quietsLeft -= quietCount(p, m)
		if best > -MateBound {
			s.skipMoves(p, order, i+1, depth, &rules)
		}
```

`skipRulesAt`, which the loop called once before its first move, and `skipMoves` are [skips.go:5-28](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/skips.go#L5-L28):

```go
type skipRules struct {
	quietsLeft    int
	exchangeFloor int
}

var skipNothing = skipRules{quietsLeft: neverLate, exchangeFloor: anyExchange}

func (s *Searcher) skipRulesAt(depth, ply, alpha, beta int) skipRules {
	if !zeroWindow(alpha, beta) || s.frames[ply].inCheck {
		return skipNothing
	}
	return skipRules{quietsLeft: s.lateMoves[depth], exchangeFloor: s.losingCaptures[depth]}
}

func (s *Searcher) skipMoves(p *board.Position, order *moveOrder, from, depth int, rules *skipRules) {
	if rules.exchangeFloor != anyExchange {
		s.skipLosingCaptures(p, order, from, depth, rules.exchangeFloor)
		rules.exchangeFloor = anyExchange
	}
	if rules.quietsLeft <= 0 {
		s.skipLateQuiets(p, order, from, depth)
		rules.quietsLeft = neverLate
	}
}
```

`skipRulesAt` reads both limits once per node. Where nothing may be skipped, at a PV node or in check, it gives `skipNothing`: a quiet-move allowance of `neverLate`, more moves than any position has, and an exchange floor of `anyExchange`, −`Infinity`, which every capture clears. The depth needs no test either: the tables hold those same values beyond depth 4. So the loop never branches on why nothing is skipped.

`skipMoves` runs each rule at most once per node:

- **Losing captures go first**, as soon as the first move has been searched and the best score allows it. Captures are ordered before quiet moves, so this pass must come early to matter.
- **Late quiet moves go** once `quietsLeft`, which the loop lowers by one for each quiet move it searches, reaches 0.

The two rules, with their tables, are [latemoves.go:8-46](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/latemoves.go#L8-L46):

```go
const (
	lateMoveMaxDepth = 4
	lateMoveBase     = 3
	neverLate        = board.MaxMoves
)

type lateMoveCounts [MaxPly + 1]int

var lateMovesByDepth = newLateMoveCounts()

func newLateMoveCounts() lateMoveCounts {
	c := neverLateCounts()
	for depth := 1; depth <= lateMoveMaxDepth; depth++ {
		c[depth] = lateMoveBase + depth*depth
	}
	return c
}

func neverLateCounts() lateMoveCounts {
	var c lateMoveCounts
	for depth := range c {
		c[depth] = neverLate
	}
	return c
}

func quietCount(p *board.Position, m chess.Move) int {
	if isQuiet(p, m) {
		return 1
	}
	return 0
}

func (s *Searcher) skipLateQuiets(p *board.Position, order *moveOrder, from, depth int) {
	checks := p.Checks()
	s.prunings.LateMoves[depth] += order.drop(from, func(i int) bool {
		return orderedByHistory(order.key(i)) && !p.GivesCheck(order.searched(i), &checks)
	})
}
```

and [losingcaptures.go:8-44](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/losingcaptures.go#L8-L44):

```go
const (
	losingCaptureMaxDepth   = 4
	losingCaptureLossPerPly = 100
	anyExchange             = -Infinity
)

type exchangeFloors [MaxPly + 1]int

var losingCaptureFloors = newLosingCaptureFloors()

func newLosingCaptureFloors() exchangeFloors {
	f := anyExchangeFloors()
	for depth := 1; depth <= losingCaptureMaxDepth; depth++ {
		f[depth] = -losingCaptureLossPerPly * depth
	}
	return f
}

func anyExchangeFloors() exchangeFloors {
	var f exchangeFloors
	for depth := range f {
		f[depth] = anyExchange
	}
	return f
}

func (s *Searcher) skipLosingCaptures(p *board.Position, order *moveOrder, from, depth, floor int) {
	s.prunings.LosingCaptures[depth] += order.drop(from, func(i int) bool {
		m := order.searched(i)
		return p.IsCapture(m) && !see(p, m, floor) && !givesCheck(p, m)
	})
}

func givesCheck(p *board.Position, m chess.Move) bool {
	checks := p.Checks()
	return p.GivesCheck(m, &checks)
}
```

`skipLateQuiets` drops the moves that `orderedByHistory` marks as history-ordered quiet moves, lesson 13's one-comparison test, so the table's move, the killers and promotions are never dropped, and keeps any that give check. `skipLosingCaptures` drops a capture when `see` says the exchange doesn't reach the floor, and it doesn't give check.

Both call `drop`, [order.go:88-99](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/order.go#L88-L99):

```go
func (o *moveOrder) drop(from int, skipped func(i int) bool) uint64 {
	kept := from
	for i := from; i < o.count; i++ {
		if !skipped(i) {
			o.entries[kept] = o.entries[i]
			kept++
		}
	}
	dropped := o.count - kept
	o.count = kept
	return uint64(dropped)
}
```

`drop` removes the skipped moves from the node's order, closing the gap. Afterwards the order holds exactly the moves that will be searched. That has three effects:

- a skipped move never gets made, so whether it gives check is asked of the board before the move, with `GivesCheck`;
- it doesn't count in the index that LMR reduces by, so the moves after it aren't reduced more because of it;
- it isn't penalised in the history when a later move cuts off ([lesson 8](08-killers-and-history.md)), because it was never tried.

A node that skipped moves and failed low stores its best score as an upper bound, as any node that fails low does.

### What to ignore for now

| Code | Lesson |
|---|---|
| `p.Checks()`, `GivesCheck`: how board tells a check without making the move | the board package |
| `s.prunings`: the counters | 16 |

## 4. When the bets fail

**Late move pruning hid a mate, with the null move.** In lesson 12's rook ending, `8/8/p1p5/1p5p/1P5p/8/PPP2K1p/4R1rk w - - 0 1`, the LMP PR ([#145](https://github.com/SuzerainY/stone-chess-go/pull/145)) recorded that the build before it proved the mate after 1.Rf1 at depth 19, after 2.06 million nodes. With LMP it played 1.Rf1 sooner but scored it as a draw, with no mate within 20 million nodes. At 3 million nodes a move it drew the ending by stalemate, where the build before LMP won it. With either the null move or LMP off, the search then found the mate. At commit `08949bc`, after the changes since, a one-off run with LMP alone switched off found no mate within 30 million nodes, while switching off the null move alone still finds it at depth 19 (lesson 12). Several rules can hide the same win, and which one matters changes as the search changes.

**SEE pruning delayed a good move.** In the SEE pruning PR ([#147](https://github.com/SuzerainY/stone-chess-go/pull/147)), the regression suite fell from 27 positions solved to 25. One was a real delay: in position `tP5Mga2I 37` of the suite, the build with LMP alone settled on the right move, 1.Rf4, after 1.1 million nodes, and with SEE pruning after 11.9 million. SEE also has a blind spot of its own, from lesson 4: it ignores pins, so a capture whose only defender is pinned looks like it loses material, and can be skipped.

## 5. Do they pay?

Before either rule was merged, a scratch build searched the moves it *would* skip, on the 48 bench positions at depth 8, to see how often they would have mattered. These **shadow counts** are in the PRs.

For LMP ([#145](https://github.com/SuzerainY/stone-chess-go/pull/145)):

| Depth | Nodes where a skipped move beats alpha | Skipped moves that succeed | Last allowed quiet that succeeds | Quiets skipped |
|---|---|---|---|---|
| 1 | 2.7% | 0.11% | 0.84% | 17% |
| 2 | 2.5% | 0.12% | 0.39% | 15% |
| 3 | 1.0% | 0.06% | 0.04% | 18% |
| 4 | 0.6% | 0.04% | 0.05% | 11% |

A skipped quiet move succeeded about once in a thousand. At depths 3 and 4 that was about as often as the last quiet move LMP still allows, which the PR examined as an alarm. It found no bug, and judged both to be near zero.

For SEE pruning ([#147](https://github.com/SuzerainY/stone-chess-go/pull/147)):

| Depth | Captures skipped | Nodes where a skipped capture beats alpha | Skipped captures that succeed | First non-losing capture that succeeds |
|---|---|---|---|---|
| 1 | 15.8% | 196 of 36,334 (0.5%) | 0.31% | 69% |
| 2 | 4.9% | 0 of 5,894 | 0% | 77% |
| 3 | 4.7% | 1 of 1,803 | 0.04% | 70% |
| 4 | 3.6% | 0 of 552 | 0% | 73% |

Then the games. LMP passed its STC quickly and by a wide margin:

```
STC: +147.38 ± 39.85 nElo, LLR 2.96 (-2.94, 2.94) [0.00, 10.00], 292 games, 8+0.08
```

SEE pruning played the full 8,000 games, the cap, without reaching the upper bound:

```
STC: +8.22 ± 7.61 nElo, LLR 2.13 (-2.94, 2.94) [0.00, 10.00], 8000 games, 8+0.08
```

An LLR above 0 at the cap passes a gainer under the project's rules, so it was merged, and the PR reads it as "the gain is likely but small". One reason it is small: nodes per second fell, by about 10% by the PR's estimate, and in its timed runs the 16.8% fewer nodes to depth 8 took only about 13% less time. Both rules are standard, so both are exempt from the LTC.

At 08949bc, on the bench, `searchstats` reports:

```
late moves: 3663755 quiet moves skipped, 115.13% per node, by depth 1: 2712758, 2: 646986, 3: 243124, 4: 60887
losing captures: 161819 skipped, 5.08% per node, by depth 1: 137541, 2: 17033, 3: 5512, 4: 1733
```

More quiet moves are skipped than there are nodes: on average more than one per node.

## 6. Try it

1. Run `go run ./cmd/searchstats` and find the two lines above.

2. Run the tests:

```
go test ./internal/search -run "TestMovesAreSkippedOnlyAtAShallowZeroWindowNodeOutOfCheck|TestLateMoveCountsAreThreePlusTheDepthSquaredUpToDepthFour|TestLosingCaptureFloorsAreMinusAHundredPerPlyUpToDepthFour|TestAFailingNodeSkipsExactlyItsLateQuietMovesAndLosingCapturesThatGiveNoCheck|TestNoQuietMoveIsSkippedWhileEveryMoveGetsMated|TestALosingCaptureSearchedFirstOrGivingCheckIsNotSkipped" -v
```

```
=== RUN   TestLateMoveCountsAreThreePlusTheDepthSquaredUpToDepthFour
--- PASS: TestLateMoveCountsAreThreePlusTheDepthSquaredUpToDepthFour (0.00s)
=== RUN   TestAFailingNodeSkipsExactlyItsLateQuietMovesAndLosingCapturesThatGiveNoCheck
--- PASS: TestAFailingNodeSkipsExactlyItsLateQuietMovesAndLosingCapturesThatGiveNoCheck (0.00s)
=== RUN   TestNoQuietMoveIsSkippedWhileEveryMoveGetsMated
--- PASS: TestNoQuietMoveIsSkippedWhileEveryMoveGetsMated (0.00s)
=== RUN   TestLosingCaptureFloorsAreMinusAHundredPerPlyUpToDepthFour
--- PASS: TestLosingCaptureFloorsAreMinusAHundredPerPlyUpToDepthFour (0.00s)
=== RUN   TestALosingCaptureSearchedFirstOrGivingCheckIsNotSkipped
--- PASS: TestALosingCaptureSearchedFirstOrGivingCheckIsNotSkipped (0.00s)
=== RUN   TestMovesAreSkippedOnlyAtAShallowZeroWindowNodeOutOfCheck
--- PASS: TestMovesAreSkippedOnlyAtAShallowZeroWindowNodeOutOfCheck (0.00s)
PASS
```

`TestAFailingNodeSkipsExactlyItsLateQuietMovesAndLosingCapturesThatGiveNoCheck`, [latemoves_test.go:75](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/latemoves_test.go#L75), works out by hand which moves a node should search at each depth and compares them with what the node actually searched.

**Find it in today's code.** Find where a node drops its late quiet moves. Is the allowance still 3 + depth², and has the roadmap's "losing captures after the quiet moves" changed when the losing captures are dropped?

## 7. Check your understanding

1. A zero-window node at depth 3, not in check. It has searched 12 quiet moves and none cut off. 30 quiet moves remain, of which 2 give check. How many are searched?
2. At depth 2, a rook takes a pawn defended by a pawn, with nothing else to recapture. Is it skipped? And if the capture gives check?
3. A node at depth 2 is being mated: its first 10 moves all score as mated. Are its late quiet moves skipped?
4. Why must the losing captures be dropped right after the first move, rather than once LMP's count is reached?

### Answers

1. 2: the two that give check. The other 28 are dropped.
2. Its exchange is 100 − 500 = −400, below −200, so it is skipped. Giving check, it is searched.
3. No. Skipping waits until the best score is above −`MateBound`, so the node keeps searching until a move avoids the mate. Once one does, the remaining late quiet moves can be skipped.
4. Captures are ordered before quiet moves, so by the time 3 + d² quiet moves have been searched, every capture has been searched too. Dropping them later would save nothing.

**Next:** [lesson 15](15-time-and-stopping.md), time and stopping: when do we stop thinking?
