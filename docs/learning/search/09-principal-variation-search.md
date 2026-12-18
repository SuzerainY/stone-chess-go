# Lesson 9: Principal variation search

**The question:** how cheaply can we prove that the other moves are no better?

Written at commit `08949bc`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search code is the same as at `97069f0`, where lessons 5 to 8 were written. The search may have changed since: to find a function in today's code, search for its name.

## 1. A yes-or-no question

Lessons 6 to 8 put the best move first, and most of the time it is. On the bench positions, 81.65% of the main search's cutoffs came from the first move searched (lesson 8's table, from `go run ./cmd/searchstats`). So once the first move is searched, the usual job for every other move is not to find its score. It is to prove that the move is no better.

That is a smaller question, and alpha-beta can ask it with a smaller window. [Lesson 1](01-negamax-and-alpha-beta.md) defined the window (alpha, beta), the cutoff, and fail-soft scores, which can lie outside the window and then are only bounds. Now take the window (alpha, alpha + 1). Scores are whole numbers, so no score lies strictly inside it. Every answer is a fail:

- a score at or below alpha, a **fail low**, means "no, this move is no better than what we have";
- a score at or above alpha + 1, a **fail high**, means "yes, it is better", but not by how much.

A window one point wide is a **zero window**, also called a null window. A search with it is a **scout**: it scouts ahead to see whether a move is worth a proper look. It is cheap because the narrowest window cuts off soonest: as soon as one reply settles the question, the rest are skipped. In the child, the window turns into (−alpha − 1, −alpha), one point wide again, so everything below a scout is searched with zero windows too.

**Principal variation search** (PVS) builds on that:

1. Search the first move with the node's own window. Its score is exact if it lies inside the window.
2. Search every later move with a scout at alpha.
3. If a scout says yes, and the node's window has room above alpha, search the move again with the window (alpha, beta) to learn its exact score and its line.

Two kinds of node follow from this, told apart by the window alone:

- a **PV node** has a window wider than one point. The root is one. So is the first child of a PV node, and so is any move searched again with the node's window. PV nodes lie along the line the search expects to be best, the principal variation of [lesson 5](05-iterative-deepening-and-the-best-line.md).
- a **zero-window node** has beta = alpha + 1. In a one-off count, not kept in the repository, Stone's search of the starting position to depth 10, all ten iterations together, visited 173 main-search nodes below the root with a wide window and 33,425 with a zero window.

At a zero-window node, the scout's window is the node's own window, so step 3 never happens there. A yes is already a cutoff.

## 2. A worked example by hand

A PV node has the window (−20, 40) and five moves, A to E, in that order. Take a plain alpha-beta search for now, with nothing pruned or reduced.

| Move | Search | Window | Score | What it means | Alpha afterwards |
|---|---|---|---|---|---|
| A | first | (−20, 40) | −2 | exact: inside the window | −2 |
| B | scout | (−2, −1) | −5 | fail low: B is worth at most −5 | −2 |
| C | scout | (−2, −1) | 3 | fail high: C is worth at least 3, and 3 < 40 | −2 |
| C | second | (−2, 40) | 19 | exact | 19 |
| D | scout | (19, 20) | 12 | fail low | 19 |
| E | scout | (19, 20) | 55 | fail high, and 55 ≥ 40: a cutoff | 55 |

Four things to notice:

- **The second search uses the current alpha**, −2, not the node's original −20. A is already worth −2, so nothing below it matters.
- **C's second search scored 19, more than the scout's 3.** The scout's fail-soft 3 was only a lower bound. In plain alpha-beta the second search can't score less than the scout said.
- **E needs no second search.** Its scout proved "at least 55", and 55 already reaches beta. The node fails high on a bound, which is all a cutoff needs.
- **B and D cost one cheap search each**, and that is the common case. A second search is the price of a wrong guess in the move order.

Without PVS, B, D and E would each be searched with the full remaining window. PVS bets that a narrow window saves more on those than the second searches cost.

## 3. Reductions add a third search

One more idea, which lesson 13 covers in full, changes the picture: **late move reductions**. A quiet move late in the order is often searched less deeply first. A move's first search is then at a **reduced depth**, less than the usual depth − 1. For now, only three facts matter:

- the first move is never reduced;
- only a quiet move ranked by its history can be reduced, not the table's move, the last line's move or a killer, and only from the fourth move on, at a node of depth 3 or more, when the side to move is not in check and the move doesn't give check;
- a PV node, the root included, reduces one ply less than a zero-window node.

A reduced scout that says yes is not trusted. It looked less deeply, and a refutation may lie just past its horizon. So it climbs a **ladder** of up to three searches, each run only if the one before said yes and wasn't interrupted:

| Rung | Depth | Window | Climbs on when |
|---|---|---|---|
| 1. The scout | reduced | (alpha, alpha + 1) | it beats alpha, **even if it reaches beta** |
| 2. The verification | depth − 1 | (alpha, alpha + 1) | it beats alpha **and** stays below beta |
| 3. The second search | depth − 1 | (alpha, beta) | — |

So a reduced search never causes a cutoff or raises alpha on its own: only a full-depth search can. And since rung 3 needs a score below beta that beats alpha, it happens only at a PV node.

Putting every case together, here is what happens to a move after its first search:

| Move | First search | Searched again when | Then |
|---|---|---|---|
| First | (alpha, beta), depth − 1 | never | — |
| Later, not reduced | (alpha, alpha + 1), depth − 1 | alpha < score < beta | (alpha, beta), depth − 1 |
| Later, reduced | (alpha, alpha + 1), reduced depth | score > alpha | (alpha, alpha + 1), depth − 1; then, if alpha < score < beta, (alpha, beta), depth − 1 |

A search interrupted by the stop or a limit is never searched again (section 4).

### The ladder in a real search

Here is the root of Stone's depth-9 search from the starting position, from a one-off trace at commit `08949bc` that printed each root move's searches and the nodes they took. The trace isn't kept in the repository, but its result is: `go depth 9` (section 6) shows the best move change from 1.Nc3 to 1.e4 at depth 9. The root's window, (−20, 40), comes from [lesson 10](10-aspiration-windows.md). The index counts from 0, as the code does, so index 10 is the eleventh move.

| Index | Move | First search | Second | Third | Score | Nodes |
|---|---|---|---|---|---|---|
| 0 | 1.Nc3 | (−20, 40), depth 8: −2 | | | −2 | 14,799 |
| 1 | 1.Nf3 | (−2, −1), depth 8: −1 | (−2, 40), depth 8: −2 | | −2 | 18,830 |
| 2 to 4 | 1.d4, 1.a4, 1.b3 | (−2, −1), depth 8: −2 | | | −2 | 118 to 946 each |
| 5 to 9 | 1.b4, 1.c3, 1.c4, 1.d3, 1.e3 | (−2, −1), depth 7: −2 | | | −2 | 142 to 1,101 each |
| 10 | **1.e4** | (−2, −1), depth 7: −1 | (−2, −1), depth 8: −1 | (−2, 40), depth 8: **19** | 19 | 9,922 |
| 11 to 16 | 1.f3, 1.f4, 1.g3, 1.g4, 1.h3, 1.h4 | (19, 20), depth 7 | | | 10 to 16 | 43 to 49 each |
| 17 to 19 | 1.Na3, 1.a3, 1.Nh3 | (19, 20), depth 6 | | | −8 to 10 | 1 each |

Read it against the tables above:

- **1.Nf3** was not reduced, and its scout said yes: −1 beats −2 and is below 40. So it was searched again with (−2, 40), and that search said −2: no better after all. Section 5 explains how a second search can disagree with the scout. A move whose second search fails low changes nothing.
- **Indices 5 to 19 were reduced.** No move before index 3 can be. At depth 9 the reduction table gives 1 ply at indices 3 and 4, 2 from index 5 and 3 from index 17, and the root, a PV node, takes one off. So indices 3 and 4 keep their full depth, 5 to 16 lose one ply, and the last three lose two.
- **1.e4 climbed all three rungs.** Its reduced scout said yes, the full-depth scout agreed, and since −1 is below 40 the root searched it a third time with its own window, which found 19. The move Stone plays from the starting position was found by the eleventh move's third search.
- **After 1.e4, alpha is 19**, so every later scout uses (19, 20). Each of those took under 50 nodes.
- **The most expensive move was the one that changed nothing.** 1.Nf3's two searches took 18,830 nodes, more than the first move's 14,799.

## 4. The code

The move loop, `searchInOrder`, is [lesson 1](01-negamax-and-alpha-beta.md)'s loop. Here it is at this commit, [negamax.go:77-110](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L77-L110):

```go
func (s *Searcher) searchInOrder(
	p *board.Position, order *moveOrder, pv chess.Move, depth, ply, alpha, beta int,
) (int, chess.Move) {
	best, bestMove := -Infinity, noMove
	rules := s.skipRulesAt(depth, ply, alpha, beta)
	for i := 0; order.has(i); i++ {
		m := order.next(i)
		u := p.Make(m)
		scout := scoutBeta(i, alpha, beta)
		reduced := s.childDepth(p, order, i, depth, ply, alpha, beta)
		score := -s.negamax(p, reduced, ply+1, -scout, -alpha, m == pv)
		if s.searchesAgain(score, scout, beta, reduced < depth-1) {
			score = s.searchAgain(p, depth, reduced, ply, alpha, beta, m == pv)
		}
		p.Unmake(m, u)
		if s.aborted {
			return Draw, noMove
		}
		best = max(best, score)
		if score > alpha {
			alpha, bestMove = score, m
			s.pv.update(ply, m)
		}
		if alpha >= beta {
			s.recordCutoff(p, order, i, depth, ply)
			break
		}
		rules.quietsLeft -= quietCount(p, m)
		if best > -MateBound {
			s.skipMoves(p, order, i+1, depth, &rules)
		}
	}
	return best, bestMove
}
```

Line 85 picks the scout's beta with `scoutBeta`, line 86 asks `childDepth` for the depth, and line 87 is the first search: the child's window is (−scout, −alpha). `scoutBeta` is [negamax.go:112-117](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L112-L117):

```go
func scoutBeta(i, alpha, beta int) int {
	if i == 0 {
		return beta
	}
	return alpha + 1
}
```

For the first move the scout's beta is the node's beta, so the first search uses the node's window. For every later move it is alpha + 1.

Whether to climb is `searchesAgain`, [negamax.go:119-121](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L119-L121), with the flag `reduced < depth-1` from line 88:

```go
func (s *Searcher) searchesAgain(score, scout, beta int, reduced bool) bool {
	return score >= scout && (score < beta || reduced) && !s.aborted
}
```

Read it case by case:

- **The first move:** `scout` is beta, so `score >= scout` means the move reached beta. Then `score < beta` is false, and the first move is never reduced, so the answer is no. A first move that reaches beta simply cuts off.
- **A later move, not reduced:** `scout` is alpha + 1, so the condition is alpha < score < beta. At a zero-window node, beta is alpha + 1 and no score qualifies.
- **A later move, reduced:** any score above alpha qualifies, `score < beta || reduced` being true.
- **An interrupted search** returns a draw score, which may lie inside the window. `!s.aborted` keeps that score from starting a search that would only be cut short, so a node limit stays exact.

The rungs are `searchAgain` and `verifyReduction`, [negamax.go:127-143](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L127-L143):

```go
func (s *Searcher) searchAgain(p *board.Position, depth, reduced, ply, alpha, beta int, onPrevious bool) int {
	if reduced < depth-1 {
		score := s.verifyReduction(p, depth, ply, alpha, onPrevious)
		if !s.searchesAgain(score, alpha+1, beta, false) {
			return score
		}
	}
	score := -s.negamax(p, depth-1, ply+1, -beta, -alpha, onPrevious)
	s.researches.record(score, alpha)
	return score
}

func (s *Searcher) verifyReduction(p *board.Position, depth, ply, alpha int, onPrevious bool) int {
	score := -s.negamax(p, depth-1, ply+1, -alpha-1, -alpha, onPrevious)
	s.reduced.record(score, alpha)
	return score
}
```

For a reduced move, `verifyReduction` searches at depth − 1 with the child's window (−alpha − 1, −alpha), which is the zero window (alpha, alpha + 1) seen from the node. Then `searchesAgain` is asked again, with alpha + 1 as the scout and `reduced` false: climb on only if alpha < score < beta. Either way, the last rung, line 134, searches at depth − 1 with (−beta, −alpha), the node's window. `s.researches` and `s.reduced` count the second searches and the verifications for `searchstats`.

Back in the loop, lines 95 to 103 treat the final score as they would any other: it raises `best`, then `alpha` and the line if it beats alpha, and it cuts off if alpha reaches beta. Only scores from the last rung a move reached get there. And since a reduced scout always climbs when it beats alpha, a score that raises alpha always comes from a full-depth search.

`childDepth`, [reductions.go:31-42](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/reductions.go#L31-L42), decides `reduced`. It is lesson 13's subject, but its last line is worth seeing now:

```go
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
```

`pvNodeDiscount` is 1 when the window is wider than one point, so a PV node reduces one ply less. That is why 1.a4 and 1.b3 kept their full depth in section 3: the table's 1 became 0.

### What to ignore for now

| Code | Lesson |
|---|---|
| `skipRulesAt`, `quietCount`, `skipMoves`: moves skipped without a search | 14 |
| The reduction table and the other rules in `childDepth` | 13 |
| `recordCutoff` | [8](08-killers-and-history.md) |
| `m == pv`, the `onPrevious` flag | [5](05-iterative-deepening-and-the-best-line.md) |
| The root's window | [10](10-aspiration-windows.md) |

## 5. When the second search disagrees

In plain alpha-beta, a scout that fails high proves the move beats alpha, so its second search must too. Stone's search isn't plain. Between the two searches:

- the transposition table has changed, because the scout stored its results (lesson 7);
- reverse futility pruning, the null move, late move pruning and SEE pruning act only at zero-window nodes (lessons 11, 12 and 14), so a wider window searches a different tree;
- a PV node reduces one ply less than a zero-window node.

A search that answers the same question differently with different windows is called **unstable**. So the second search can fail low, as 1.Nf3's did. `searchstats` counts it: on the bench, 4,529 moves were searched a second time with the node's window, 0.14 for every hundred nodes, and 691 of those, about 15%, failed low. The loop handles that case without special code: a score at or below alpha raises nothing, so the best move and the line stay as they were.

The verification is there because a reduced scout's yes is often wrong. On the bench, 352,809 moves were reduced. Of those, 4,262 scouts beat alpha and were verified at full depth, and only 1,425 still beat alpha there, one in three. Two in three of the reduced scouts that said yes were wrong at full depth.

The tests keep the exact cases. `TestPVSScoresMatchPlainAlphaBetaWithoutPruning` checks that, with the table, the reductions and the pruning off, PVS gives exactly plain alpha-beta's scores. `TestOnlyALaterMoveInsideAWideWindowIsSearchedAgain` counts the second searches at a node for three windows. `TestAReducedScoutThatBeatsAlphaIsSearchedAgainEvenAtBeta` checks every case of `searchesAgain`, [reductions_test.go:173](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/reductions_test.go#L173).

## 6. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end. The `nps` and `time` figures depend on the machine.

1. Search the starting position to depth 9:

```
ucinewgame
position startpos
go depth 9
```

```
info depth 1 score cp 24 nodes 26 nps 26000 time 0 pv b1c3
info depth 2 score cp 10 nodes 123 nps 123000 time 0 pv b1c3 b8c6
info depth 3 score cp 24 nodes 353 nps 353000 time 0 pv b1c3 b8c6 g1f3
info depth 4 score cp 10 nodes 762 nps 762000 time 0 pv b1c3 b8c6 g1f3 g8f6
info depth 5 score cp 6 nodes 2245 nps 2245000 time 1 pv b1c3 b8c6 g1f3 g8f6 d2d4
info depth 6 score cp 10 nodes 3328 nps 1664000 time 2 pv b1c3 b8c6 g1f3 g8f6 d2d4 d7d5
info depth 7 score cp 6 nodes 10513 nps 1752166 time 6 pv b1c3 b8c6 g1f3 g8f6 d2d4 d7d5 c1e3
info depth 8 score cp 10 nodes 14825 nps 1853125 time 8 pv b1c3 b8c6 g1f3 g8f6 d2d4 d7d5 c1e3 c8f5
info depth 9 score cp 19 nodes 62847 nps 2244535 time 28 pv e2e4 b8c6 g1f3
bestmove e2e4
```

Depth 9 cost more than depths 1 to 8 together. Section 3's trace shows where it went: 18,830 nodes on 1.Nf3's two searches, which changed nothing, and 9,922 on 1.e4's three.

2. Count the second searches and the verifications on the bench, with `go run ./cmd/searchstats`. The two lines to read:

```
second searches: 4529, 0.14% per node, 691 failing low
reductions: 352809 moves reduced, 4262 verified at full depth, 1425 failing high, 0.40% of those reduced
```

3. Run the tests:

```
go test ./internal/search -run "TestPVSScoresMatchPlainAlphaBetaWithoutPruning|TestOnlyALaterMoveInsideAWideWindowIsSearchedAgain|TestAReducedScoutThatBeatsAlphaIsSearchedAgainEvenAtBeta|TestAZeroWindowSearchVerifiesItsReductionsWithoutWideningTheWindow|TestAMateFoundByALaterRootMoveIsExactThroughTheSecondSearch" -v
```

```
=== RUN   TestPVSScoresMatchPlainAlphaBetaWithoutPruning
--- PASS: TestPVSScoresMatchPlainAlphaBetaWithoutPruning (3.02s)
=== RUN   TestOnlyALaterMoveInsideAWideWindowIsSearchedAgain
--- PASS: TestOnlyALaterMoveInsideAWideWindowIsSearchedAgain (0.00s)
=== RUN   TestAMateFoundByALaterRootMoveIsExactThroughTheSecondSearch
--- PASS: TestAMateFoundByALaterRootMoveIsExactThroughTheSecondSearch (0.00s)
=== RUN   TestAReducedScoutThatBeatsAlphaIsSearchedAgainEvenAtBeta
--- PASS: TestAReducedScoutThatBeatsAlphaIsSearchedAgainEvenAtBeta (0.00s)
=== RUN   TestAZeroWindowSearchVerifiesItsReductionsWithoutWideningTheWindow
--- PASS: TestAZeroWindowSearchVerifiesItsReductionsWithoutWideningTheWindow (0.00s)
PASS
```

**Find it in today's code.** Find the function that decides whether a move's first search is followed by another. Does a reduced move that beats alpha still get a full-depth zero-window search before one with the node's window?

## 7. Check your understanding

1. A PV node has the window (10, 100), and alpha is still 10. Its third move is not reduced, and its scout scores 150. What happens next?
2. At the same node, a later move is reduced, and its scout scores 150. Which searches follow, and with which windows? Give both outcomes if the verification scores 150 or 50.
3. A zero-window node has the window (30, 31). A reduced move scouts 40. Which searches follow? Can a move at this node ever be searched with a wider window?
4. In section 3, 1.Nf3's scout said −1 and its second search said −2. Why can't that happen in plain alpha-beta, and why can it in Stone?

### Answers

1. Nothing more for that move. A full-depth scout that reaches beta proves the move is worth at least 150, which is enough for a cutoff. The node fails high with 150.
2. First the verification at depth − 1 with (10, 11). If it scores 150, that is at or above beta, so there is no third search: the move cuts off at full depth. If it scores 50, then 10 < 50 < 100, so the move is searched a third time with (10, 100), and its exact score decides.
3. Only the verification, at depth − 1 with (30, 31). If it says yes, the node cuts off; if no, the move stands rejected. Never: at a zero-window node, beta is alpha + 1, so no score is above alpha and below beta.
4. In plain alpha-beta, a fail high is a proof: the move is worth at least −1, so any later search of it must find at least that. In Stone, the scout ran with a zero window and the second search with a wide one, so pruning rules that act only at zero-window nodes, the transposition table's new entries and the PV node's smaller reductions all made the second tree different from the first.

**Next:** [lesson 10](10-aspiration-windows.md), aspiration windows: can we guess the score first?
