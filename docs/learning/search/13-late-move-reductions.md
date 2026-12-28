# Lesson 13: Late move reductions

**The question:** must every move be searched equally deep?

Written at commit `08949bc`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. The bet: late moves are bad moves

Lessons 6 to 8 sort the moves so that the best come first: the table's move, the captures that win material, the killers, then the quiet moves by their history. By the time the search reaches the twentieth quiet move of a node, it has usually already found the move that matters. On the bench, not counting the table's move, 86.15% of the cutoffs by quiet moves came from one of the first three moves searched (lesson 8).

**Late move reductions** (LMR) bet on that order: a quiet move late in the list is probably bad, so search it less deeply. If the shallow search agrees that it's bad, which is the usual case, time is saved. If the shallow search says it's good, the move is searched again at full depth before its score counts. That is lesson 9's ladder:

1. the scout, at the reduced depth, with the zero window at alpha;
2. if it beats alpha, even at beta, the verification: full depth, same zero window;
3. at a PV node, if the score lies inside the window, the second search with the node's window.

So LMR never accepts a shallow "yes". Its risk is a shallow "no": a good move that the reduced search doesn't see as good, and that is then never searched at full depth.

## 2. How much, and for which moves

The reduction, in plies, comes from a table built once from a formula, by the node's depth and the move's **index**, its place in the node's order counted from 0:

r = floor(0.5 + ln(depth) × ln(index + 1) / 2.5)

with every entry for depths below 3 or indices below 3 set to 0. A few values:

| Depth \ index | 3 | 4 | 5 | 7 | 10 | 15 | 20 | 30 |
|---|---|---|---|---|---|---|---|---|
| 3 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 2 |
| 5 | 1 | 1 | 1 | 1 | 2 | 2 | 2 | 2 |
| 8 | 1 | 1 | 1 | 2 | 2 | 2 | 3 | 3 |
| 10 | 1 | 1 | 2 | 2 | 2 | 3 | 3 | 3 |
| 12 | 1 | 2 | 2 | 2 | 2 | 3 | 3 | 3 |

Both logarithms grow slowly, so the reduction grows with depth and with lateness, but gently: at most 3 plies in this table.

A worked example: a zero-window node at depth 8, and its eleventh move, index 10, a quiet move ordered by its history. r = floor(0.5 + ln 8 × ln 11 / 2.5) = floor(0.5 + 2.079 × 2.398 / 2.5) = floor(2.49) = 2. Instead of depth 7, the move gets depth 8 − 1 − 2 = 5. At a PV node the reduction is one ply less, so depth 6.

A move is reduced only when every rule holds:

- the table gives a positive r, so the depth is at least 3 and the move is the fourth or later;
- the move is a quiet move ordered by its history: not the table's move, not the previous line's move, not a capture or a promotion, not a killer;
- the side to move is not in check;
- the move doesn't give check.

Castling is quiet, so it can be reduced. The child is never searched below depth 1, so a reduced move never drops straight into quiescence.

## 3. The code

All of it is in reductions.go, [reductions.go:9-46](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/reductions.go#L9-L46):

```go
const (
	minReducedDepth  = 3
	minReducedMove   = 3
	reductionBias    = 0.5
	reductionDivisor = 2.5
	minChildDepth    = 1
)

type reductionTable [MaxPly + 1][board.MaxMoves]uint8

var lateMoveReductions = newReductionTable()

func newReductionTable() reductionTable {
	var t reductionTable
	for depth := minReducedDepth; depth <= MaxPly; depth++ {
		for i := minReducedMove; i < board.MaxMoves; i++ {
			t[depth][i] = uint8(reductionBias + math.Log(float64(depth))*math.Log(float64(i+1))/reductionDivisor)
		}
	}
	return t
}

func (s *Searcher) childDepth(child *board.Position, order *moveOrder, i, depth, ply, alpha, beta int) int {
	r := int(s.reductions[depth][i]) - pvNodeDiscount(alpha, beta)
	if r <= 0 || !orderedByHistory(order.key(i)) || s.frames[ply].inCheck || child.InCheck() {
		return depth - 1
	}
	s.reduced.Reduced++
	return max(depth-1-r, minChildDepth)
}

func pvNodeDiscount(alpha, beta int) int {
	return min(beta-alpha-1, 1)
}

func orderedByHistory(key int) bool {
	return uint(key+historyLimit) <= 2*historyLimit
}
```

`newReductionTable` fills the table from the formula; its loops start at `minReducedDepth` and `minReducedMove`, 3 each, so the rest stays 0. `childDepth` is called by the move loop for every move (lesson 9) and asks, cheapest first:

1. **`r <= 0`**, after `pvNodeDiscount` has taken a ply off at a PV node;
2. **`orderedByHistory`**, read from the move's order key;
3. **`s.frames[ply].inCheck`**, from the frame (lesson 11);
4. **`child.InCheck()`**, whether the move gives check, asked of the position after the move, and last because it costs the most.

`orderedByHistory` deserves a second look. A quiet move's order key is its history score, which lesson 8 bounds to ±16,384, `historyLimit`. Every other kind of move is keyed outside that range: the table's move and the captures far above, the killers just above, at 16,385 and 16,386, and underpromotions far below. So "is this a history-ordered quiet move?" is "is the key within ±16,384?", and `uint(key+historyLimit) <= 2*historyLimit` asks it with one comparison: a key below −16,384 becomes a negative number, which as an unsigned number is huge.

### What to ignore for now

| Code | Lesson |
|---|---|
| `Reductions` and its counters | [9](09-principal-variation-search.md), 16 |
| Why a skipped move doesn't count in the index | [14](14-late-move-and-see-pruning.md) |

## 4. When the bet fails: a queen sacrifice

[Lesson 10](10-aspiration-windows.md) showed Stone finding the mate in two of Win at Chess #1, `2rr3k/pp3pp1/1nnqbN1p/3pN3/2pP4/2P3Q1/PPB4P/R4RK1 w - - 0 1`, only at depth 11. 1.Qg6 is the kind of move LMR bets against: a quiet queen move onto a square a pawn attacks.

```
8  . . r r . . . k
7  p p . . . p p .
6  . n n q b N . p
5  . . . p N . . .
4  . . p P . . . .
3  . . P . . . Q .
2  P P B . . . . P
1  R . . . . R K .
   a b c d e f g h
```

A one-off trace at commit `08949bc`, not kept in the repository, printed 1.Qg6's searches at the root. At every depth from 3 to 11 it came between the 35th and the 59th move, and it was reduced every time, by 1 to 3 plies. At depth 10 its reduced scout scored 127 with alpha at 127, one point short of the "yes" that would have earned a full-depth search. At depth 11 the reduced scout scored 118 against an alpha of 117, the verification agreed, and the move went on to fail high and mate.

In a second one-off run, with only LMR switched off, Stone found the mate at depth 8, after 822,232 nodes. With LMR it found it at depth 11, after 816,359. So the mate came three plies "later", but at the same cost. That is the right way to judge a reduction: by nodes, which are time, not by depth, which LMR changes the meaning of.

It doesn't always come out even. On the mate suite's m2-10 of lesson 11, LMR off also finds the mate at depth 8, but after 204,141 nodes instead of 24,400. And the LMR PR reports a loss: in lesson 12's rook ending, the build before LMR proved the mate in ten at depth 20, after 638.7 million nodes; with LMR it was not proved by depth 62.

## 5. Does it pay?

LMR was merged in [#138](https://github.com/SuzerainY/stone-chess-go/pull/138). Nodes to complete each depth, summed over the 48 bench positions, from its description:

| Depth | Before | With LMR | Change |
|---|---|---|---|
| 5 | 1,315,068 | 589,908 | −55.1% |
| 6 | 3,733,738 | 1,146,745 | −69.3% |
| 7 | 13,354,049 | 2,699,873 | −79.8% |
| 8 | 31,954,151 | 5,112,836 | −84.0% |

Its STC:

```
STC: +190.15 ± 43.42 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 10.00], 246 games, 8+0.08
```

It ran no LTC: its rules and constants are the standard ones, which the project's rules exempt from the long test (`LTC-exempt: standard late move reductions`). Like the others, the SPRT stopped early, so the figure overstates the gain.

At 08949bc, on the bench, `searchstats` reports:

```
reductions: 352809 moves reduced, 4262 verified at full depth, 1425 failing high, 0.40% of those reduced
```

Of every 1,000 reduced moves, about 12 beat alpha at the reduced depth and were checked at full depth, and about 4 of those still beat alpha there. The other 988 were never searched at full depth, and that is where the saving comes from.

## 6. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end.

1. Rerun lesson 10's Win at Chess #1 to depth 11 and look at depth 10's line: a score of 127, with 1.Qg6 nowhere in sight, one ply before the mate.

2. Count the reductions with `go run ./cmd/searchstats`, as in section 5.

3. Run the tests:

```
go test ./internal/search -run "TestReductionTableIsTheTruncatedLogFormulaFromDepthThreeAndTheFourthMove|TestOnlyQuietMovesThatAreNeitherKillersNorFirstAreReducible|TestReducedDepthFollowsTheTableTheNodeAndTheMove|TestAZeroReductionTableReducesNothing" -v
```

```
=== RUN   TestReductionTableIsTheTruncatedLogFormulaFromDepthThreeAndTheFourthMove
--- PASS: TestReductionTableIsTheTruncatedLogFormulaFromDepthThreeAndTheFourthMove (0.00s)
=== RUN   TestOnlyQuietMovesThatAreNeitherKillersNorFirstAreReducible
--- PASS: TestOnlyQuietMovesThatAreNeitherKillersNorFirstAreReducible (0.00s)
=== RUN   TestReducedDepthFollowsTheTableTheNodeAndTheMove
--- PASS: TestReducedDepthFollowsTheTableTheNodeAndTheMove (0.00s)
=== RUN   TestAZeroReductionTableReducesNothing
--- PASS: TestAZeroReductionTableReducesNothing (0.02s)
PASS
```

`TestAZeroReductionTableReducesNothing` sets the table to zeros, the way the plain alpha-beta oracle turns LMR off.

**Find it in today's code.** Find the function that gives each move its depth. Is the reduction still the log formula with a divisor of 2.5, and does it still depend only on the depth, the index and whether the node is a PV node? Stronger engines also use the move's history; has Stone started to?

## 7. Check your understanding

1. A zero-window node at depth 5. Its moves are: the table's move, two captures, two killers, then quiet moves by history. Which is the first move that can be reduced, and by how much?
2. At a PV node at depth 3, can any move be reduced?
3. A reduced move's scout scores exactly alpha. Is it searched again?
4. Why is a move that gives check never reduced?

### Answers

1. The quiet moves start at index 5, the sixth move. The table gives r = 1 at depth 5, index 5, so it is searched at depth 5 − 1 − 1 = 3 instead of 4. The killers, at indices 3 and 4, are not reduced: they are keyed outside ±16,384.
2. Only from index 30: below it the table gives 1, and the PV node takes a ply off, leaving 0. At index 30 and later the table gives 2, so 1 remains.
3. No. Only a score above alpha climbs the ladder; a score of exactly alpha is a fail low, and the move stands rejected, as 1.Qg6's did at depth 10.
4. A check forces the reply and often starts a tactic: exactly the kind of move whose value shows only deeper. The rule keeps forcing lines at full depth. The package documentation notes a consequence for mates: the final mating move gives check, so it is never reduced.

**Next:** [lesson 14](14-late-move-and-see-pruning.md), skipping moves: which moves need no search at all?
