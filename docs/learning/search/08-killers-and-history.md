# Lesson 8: Killers and history

**The question:** how do we rank moves that capture nothing?

Written at commit `97069f0`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. Learning from cutoffs

[Lesson 6](06-move-ordering-captures.md) ranked captures by what they take. A **quiet move**, one that neither captures nor promotes, takes nothing, so there is nothing to rank it by on the board alone. Castling counts as quiet. Yet most moves in most positions are quiet, and many refutations are quiet too: a mating move, a fork, a pin, a pawn push that traps a piece.

So Stone learns. Every time a quiet move causes a cutoff, the search remembers it in two ways:

- **Killer moves**: each ply keeps the last two quiet moves that caused a cutoff there. A move that refuted one position at this ply often refutes its **siblings**, the other positions at the same ply reached by other moves of the parent. The name comes from the idea that the move "kills" the opponent's previous move.
- **The history table**: a score for every quiet move, by side to move and from-square and to-square. It rises when the move causes a cutoff, anywhere in the tree, and falls when the move was tried and failed before another quiet move cut off. Over a search it learns which moves tend to work.

Both use the same chess intuition. If ...Re1 mated after one White move, it probably mates after many others.

## 2. A killer at work

This is lesson 1's position again, White to move: `4r1k1/5ppp/2p5/3p4/8/8/5PPP/3Q2K1 w - - 0 1`

```
8  . . . . r . k .
7  . . . . . p p p
6  . . p . . . . .
5  . . . p . . . .
4  . . . . . . . .
3  . . . . . . . .
2  . . . . . P P P
1  . . . Q . . K .
   a b c d e f g h
```

Most queen moves off the first rank allow 1...Re1#. Three don't: 1.Qd2 still guards e1, 1.Qe2 blocks the file and is taken by 1...Rxe2, and after 1.Qd3 the queen can block 1...Re1+ with 2.Qf1. Here is part of what Stone's depth-2 search does, from a one-off trace at commit `97069f0` that printed each Black reply and the ply-1 killers. The trace isn't kept in the repository. By the time White tries 1.Qc2, the two killers at ply 1 are ...f5 and ...g5, from earlier cutoffs:

| White's move | Black's replies, in the order tried | Killers at ply 1 afterwards |
|---|---|---|
| 1.Qc2 | ...f5, ...g5, ...f6, ...g6, ...**Re1#**: cutoff | Re1, f5 |
| 1.Qe2 | ...**Rxe2**: a capture, cutoff | unchanged: a capture's cutoff teaches nothing |
| 1.Qb3 | ...**Re1#** first, as the first killer: cutoff | Re1, f5 |
| 1.Qf3 | ...**Re1#** first: cutoff | Re1, f5 |
| 1.Qa4, 1.Qg4, 1.Qh5 | ...**Re1#** first each time: cutoff | Re1, f5 |

After 1.Qc2, Black had to try four quiet moves before finding the mate. After that, the killer refuted each of the next five queen moves with a single reply.

The trace also shows how short a killer's memory is. Re1 had been a killer earlier in the same iteration, but later cutoffs by ...f5 and ...g5 pushed it out before 1.Qc2 came up. A pair of killers holds only the last two.

## 3. The code: what is remembered

All of it happens in `recordCutoff`, called by the move loop when a move reaches beta, [negamax.go:145-159](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L145-L159):

```go
func (s *Searcher) recordCutoff(p *board.Position, order *moveOrder, cut, depth, ply int) {
	s.cutoffs.count(p, order, cut)
	m := order.searched(cut)
	if !isQuiet(p, m) {
		return
	}
	s.frames[ply].killers.add(m)
	delta := historyDelta(depth)
	s.history.reward(p.Side(), m, delta)
	for i := range cut {
		if tried := order.searched(i); isQuiet(p, tried) {
			s.history.reward(p.Side(), tried, -delta)
		}
	}
}
```

- `s.cutoffs.count` only counts the cutoff for statistics (section 5).
- A capture or promotion that cuts off teaches nothing: the function returns.
- A quiet move becomes the first killer at this ply.
- Its history entry is rewarded by `delta`, and every quiet move searched *before* it at this node is penalised by the same amount. Those moves were tried and failed to cut, so they should come later next time.

The killers, `killerPair.add`, [history.go:51-55](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/history.go#L51-L55):

```go
func (k *killerPair) add(m chess.Move) {
	if k[0] != m {
		k[1], k[0] = k[0], m
	}
}
```

The new move becomes the first killer and the old first becomes the second, unless the new move is already the first. That is how Re1 and f5 traded places in the table above.

Each ply's killers live in that ply's **frame**, the small record of what the node at each ply keeps, in `frame.go`. `Search` empties them at its start, through `clearKillers`, [frame.go:31-35](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/frame.go#L31-L35), because the positions at ply 5 of the last search are not the positions at ply 5 of this one: the game has moved on by two plies.

### The history's arithmetic

The history update, [history.go:57-64](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/history.go#L57-L64):

```go
func historyDelta(depth int) int {
	return min(depth*depth, maxHistoryDelta)
}

func (h *historyTable) reward(side chess.Color, m chess.Move, delta int) {
	entry := &h[side][butterfly(m)]
	*entry += int32(historyScale*delta - int(*entry)*max(delta, -delta)/historyDivisor)
}
```

- `delta` is the depth squared, capped at 400. A cutoff deep in the tree, near the leaves, teaches little. A cutoff with many plies left below it decided a lot, so it counts more. The cap is reached at depth 20.
- The update is `entry += 32 × delta − entry × |delta| / 512`. The first term moves the entry towards the reward. The second term pulls it back towards 0, harder the larger the entry already is. So an entry can never leave the range from −16,384 to +16,384: at +16,384 a reward adds 32 × delta and takes away 16,384 × delta / 512, which is also 32 × delta.

By hand, for a quiet move that keeps cutting off at depth 5, delta = 25:

| Event | Computation | Entry |
|---|---|---|
| Start | | 0 |
| First cutoff | 0 + 32 × 25 − 0 = 0 + 800 | **800** |
| Second cutoff | 800 + 800 − 800 × 25 / 512 = 800 + 800 − 39 | **1561** |
| Searched before another move's cutoff, delta −25 | 1561 − 800 − 1561 × 25 / 512 = 1561 − 800 − 76 | **685** |

Go's integer division truncates: 20,000 / 512 is 39, and 39,025 / 512 is 76. The second reward added only 761, not 800: the entry is already climbing its curve. A move rewarded at depth 5 again and again creeps towards 16,384, but never passes it.

The table is indexed by the side to move and by the move's from-square and to-square, `butterfly`, [history.go:33-35](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/history.go#L33-L35). 2 × 64 × 64 entries of 4 bytes: 32 kilobytes. Unlike the killers, the history is kept for the whole game, and only `NewGame`, sent as `ucinewgame`, clears it.

## 4. The code: how quiet moves are ranked

When `fill` (lesson 6) meets a move with the quiet key 0, it asks the killers and history instead, through `quietOrder.key`, [history.go:41-49](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/history.go#L41-L49):

```go
func (q *quietOrder) key(m chess.Move) int {
	switch m {
	case q.killers[0]:
		return firstKillerKey
	case q.killers[1]:
		return secondKillerKey
	}
	return int(q.history[butterfly(m)])
}
```

The keys, [history.go:8-17](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/history.go#L8-L17):

```go
const (
	numKillers      = 2
	butterflySize   = chess.NumSquares * chess.NumSquares
	historyScale    = 32
	historyDivisor  = 512
	historyLimit    = historyScale * historyDivisor
	maxHistoryDelta = 400
	secondKillerKey = historyLimit + 1
	firstKillerKey  = historyLimit + 2
)
```

- The first killer's key is 16,386 and the second's 16,385. Every history score lies within ±16,384, so the killers always come before the other quiet moves.
- All of them are below `queenPromotionKey`, 32,768, and above the underpromotions, so the order of lesson 6 is kept: captures, quiet queen promotions, killers, the other quiet moves by history, underpromotions.

A killer is just a move: a from-square, a to-square and a kind. At a sibling node it may be illegal, or a capture. It only raises the key of a legal move that `fill` generated and that is quiet *in this position*. A killer that captures here is ordered as a capture.

`quietOrderAt` gives the move ordering the ply's killers and the side's history, [history.go:29-31](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/history.go#L29-L31). Quiescence uses it too, to order its quiet escapes from check, but it never calls `recordCutoff`: quiescence teaches nothing.

## 5. How well does it work?

The last column of `searchstats` measures the ordering of quiet moves alone. From `go run ./cmd/searchstats`:

```
move	hash	noisy	quiet	all	all cumulative	quiet cumulative
1	92942	196723	36400	326065	81.65%	40.39%
2	0	16741	29149	45890	93.14%	72.73%
3	0	2406	12096	14502	96.77%	86.15%
4	0	308	5104	5412	98.13%	91.81%
```

Of all the cutoffs made by quiet moves on the bench positions, not counting the table's or the old PV's move, 86.15% came from one of the first three moves searched. Before the killers and history arrived, quiet moves were tried in the order the generator happened to produce them.

### What Stone doesn't have yet

The roadmap's Phase 5 plans **continuation history**: scoring a quiet move also by the piece and square of the moves one and two plies before it. It answers "which reply works against *this* move?", which plain history can't, and the roadmap estimates it at +15 to +35 Elo. Phase 6 plans **capture history**, the same learning for captures, which today are ranked by MVV-LVA alone.

### What to ignore for now

| Code | Lesson |
|---|---|
| `s.cutoffs.count` and the `Cutoffs` table | 16 |
| `frame`'s other fields: `eval`, `inCheck`, `afterNull` | 11, 12 |
| LMR reading whether a move is ordered by history, `orderedByHistory` | 13 |

## 6. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type `ucinewgame` before each new `position`, and `quit` only at the end. The `nps` and `time` figures depend on the machine.

The history is why `ucinewgame` matters even more than lesson 7 suggested: it carries over between searches, while the killers don't. Search the starting position twice, the second time without `ucinewgame`. Wait for the first `bestmove` before typing the second `go`, because a new `go` stops a search that is still running:

```
ucinewgame
position startpos
go depth 10
go depth 10
```

The second search takes 22 nodes at depth 1, not 26, and only 1,055 in all, because the first search left its table and its history behind. The full output is in [lesson 5](05-iterative-deepening-and-the-best-line.md#6-try-it).

Then the tests:

```
go test ./internal/search -run "TestKillersOrderAfterQuietQueenPromotionsAndBeforeOtherQuietMoves|TestHistoryRewardRaisesAndPenaltyLowers|TestHistoryStaysWithinItsLimitBelowTheKillers|TestAQuietCutoffTeachesTheKillersAndTheHistory|TestACaptureCutoffTeachesNothing|TestASearchStartsWithNoKillers|TestNewGameForgetsTheHistory" -v
```

```
=== RUN   TestKillersOrderAfterQuietQueenPromotionsAndBeforeOtherQuietMoves
--- PASS: TestKillersOrderAfterQuietQueenPromotionsAndBeforeOtherQuietMoves (0.00s)
=== RUN   TestHistoryRewardRaisesAndPenaltyLowers
--- PASS: TestHistoryRewardRaisesAndPenaltyLowers (0.00s)
=== RUN   TestHistoryStaysWithinItsLimitBelowTheKillers
--- PASS: TestHistoryStaysWithinItsLimitBelowTheKillers (0.00s)
=== RUN   TestAQuietCutoffTeachesTheKillersAndTheHistory
--- PASS: TestAQuietCutoffTeachesTheKillersAndTheHistory (0.00s)
=== RUN   TestACaptureCutoffTeachesNothing
--- PASS: TestACaptureCutoffTeachesNothing (0.00s)
=== RUN   TestASearchStartsWithNoKillers
--- PASS: TestASearchStartsWithNoKillers (0.00s)
=== RUN   TestNewGameForgetsTheHistory
--- PASS: TestNewGameForgetsTheHistory (0.00s)
PASS
```

**Find it in today's code.** Find the function that runs after a cutoff and teaches the killers and the history. Has continuation history been added, and if so, where is its table?

## 7. Check your understanding

1. A ply's killers are (Re1, f5). Then ...g5 causes a cutoff there, and after that ...f5 again. What are the killers now?
2. An entry stands at 1,561. A move searched before a cutoff at depth 3 is penalised. What is the entry afterwards?
3. Why are the killers cleared at the start of every search, while the history is kept for the whole game?

### Answers

1. After ...g5: (g5, Re1). After ...f5: (f5, g5). Re1 is gone.
2. At depth 3, delta = 9, and the penalty uses −9: 1,561 + 32 × (−9) − 1,561 × 9 / 512 = 1,561 − 288 − 27 = **1,246**, since 14,049 / 512 truncates to 27.
3. A killer belongs to a ply, and the positions at a given ply change completely after the game moves on. The history belongs to moves, by side and squares, and a good square for a knight tends to stay good for a while. Penalties and the pull towards 0 let it forget slowly, and `ucinewgame` clears it for a new game.

**Next:** [lesson 9](09-principal-variation-search.md), principal variation search: how cheaply can we prove that the other moves are no better?
