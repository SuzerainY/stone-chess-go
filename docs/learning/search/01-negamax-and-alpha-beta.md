# Lesson 1: Negamax and alpha-beta

**The question:** how does an engine choose a move, and how can it skip most of the tree without changing the answer?

Written at commit `a591a53`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. The tree

- A **node** is a position. The **root** is the position on the board now.
- A **ply** is one move by one side. In our code, `ply` counts how far we are from the root, and `depth` counts how many plies are left to search.
- A **leaf** is where we stop and ask the evaluation for a score. Scores are in centipawns, so 100 is one pawn.

Here is a tree two plies deep. White has three moves, and Black has three replies to each. Scores are from White's side.

```
Root (White to move)
├── A   Black's replies lead to   30,  50,  40
├── B   Black's replies lead to   60,  20, -40
└── C   Black's replies lead to   10,  80,  70
```

## 2. Minimax: assume the best reply

You can't hope for 80 after move C, because Black chooses the reply. Black picks the lowest score, then White picks the highest of those results.

| Move | Black picks the lowest | Result |
|---|---|---|
| A | min(30, 50, 40) | **30** |
| B | min(60, 20, -40) | **-40** |
| C | min(10, 80, 70) | **10** |

White picks max(30, -40, 10) = **30**, so White plays A.

## 3. Negamax: one function for both sides

Minimax seems to need two functions, one that maximises and one that minimises. But what is good for White is equally bad for Black, so one rule is enough:

> Every score is from the point of view of the side to move. A child's score is negated on the way up.

Each side then simply takes the maximum:

| Move | Black's maximum of the negated scores | Root negates it |
|---|---|---|
| A | max(-30, -50, -40) = -30 | 30 |
| B | max(-60, -20, 40) = 40 | -40 |
| C | max(-10, -80, -70) = -10 | 10 |

The root takes max(30, -40, 10) = 30, the same answer.

Our tests keep this plain algorithm as a trusted reference, in [negamax_test.go:60-64](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax_test.go#L60-L64):

```go
	best := -Infinity
	for _, m := range moves {
		best = max(best, childScore(p, m, depth, ply))
	}
	return best
```

The negation is inside `childScore`, at [negamax_test.go:34](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax_test.go#L34):

```go
	return -minimax(p, depth-1, ply+1)
```

The evaluation must also speak for the side to move. It does, in [eval.go:14](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/eval/eval.go#L14), where `tempo` is a small bonus for having the move:

```go
	return white*whiteSign[p.Side()] + tempo(ph)
```

## 4. Alpha-beta: stop when the answer can't matter

Minimax read all nine leaves. Did it need to?

Suppose White has searched A and knows it is worth 30. White now looks at B, and Black's second reply leads to 20. **Stop.** Black can already hold B to 20 or less, and White has 30 in hand. Whatever B's third reply is worth, White won't play B.

That reply is a **refutation**. It needn't be Black's best answer, only good enough to reject the move.

To do this, the search carries two numbers, called the **window**:

- **alpha** is the score the side to move has already secured.
- **beta** is the limit the opponent will allow. If we reach it, they avoid this position, because they have something better earlier in the tree.

When alpha reaches beta, we stop. That is a **cutoff**, or **fail high**, and the node is a **cut node**. If no move beats alpha, the node **fails low**.

One level down, the players swap roles, and my secured score becomes your limit. So the child gets the window `(-beta, -alpha)`.

### Follow it by hand

Scores in each row are from the view of the side to move at that node.

| Step | Node | Window | Child's score | Best | Alpha | What happens |
|---|---|---|---|---|---|---|
| 1 | A (Black) | (-∞, +∞) | -30 | -30 | -30 | continue |
| 2 | A | | -50 | -30 | -30 | continue |
| 3 | A | | -40 | -30 | -30 | A returns -30 |
| 4 | Root (White) | (-∞, +∞) | 30 | 30 | **30** | White has secured 30 |
| 5 | B (Black) | (-∞, **-30**) | -60 | -60 | -60 | continue |
| 6 | B | | -20 | -20 | -20 | -20 ≥ -30: **cutoff**, skip the last reply |
| 7 | Root | | 20 | 30 | 30 | B is no better |
| 8 | C (Black) | (-∞, **-30**) | -10 | -10 | -10 | -10 ≥ -30: **cutoff**, skip two replies |
| 9 | Root | | 10 | 30 | 30 | the root returns **30** |

We visited 6 leaves instead of 9, with the same move and score.

### A cutoff score is only a bound

Alpha-beta said B is worth 20, and minimax said -40. After a cutoff we know only that B is worth **at most** 20 to White. Such a score is a **bound**, which matters again in lesson 7.

### Order decides the savings

Search the same tree in the order C, B, A and you visit all 9 leaves. In the best order you visit only 5.

In a real position the effect is large. These are the positions reached at depth 0 in a middlegame with 46 legal moves, `r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10`. They were counted with a one-off test at commit `9d7a5d7` that is not kept in the repository.

| Depth | Minimax | Alpha-beta, unsorted | Alpha-beta, captures first |
|---|---|---|---|
| 1 | 46 | 46 | 46 |
| 2 | 2,079 | 408 | 463 |
| 3 | 89,890 | 8,020 | 5,820 |
| 4 | 3,894,594 | 59,560 | 36,586 |

All three gave the same score at every depth. At depth 4 that is about 1/106 of the work. With perfect ordering, alpha-beta searches roughly **twice as deep** as minimax for the same effort.

## 5. A refutation on the board

White to move: `4r1k1/5ppp/2p5/3p4/8/8/5PPP/3Q2K1 w - - 0 1`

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

Can the queen take on d5?

Suppose White has already searched 1.f4 and secured 155. Now we try **1.Qxd5**. Black has 20 legal replies, and Black's window is (-∞, -155).

Stone tries 1...cxd5 first, because it is the only capture. Black has won the queen and scores 682. Since 682 ≥ -155, that is a cutoff, and Stone never looks at the other 19 replies. (The 682 comes from the same one-off test as the table above.)

One of those is **1...Re1#**. The queen has left the first rank, and White's own pawns shut in the king.

So the search says Qxd5 is worth at most -682, when in truth White gets mated. It doesn't matter, because losing the queen is already enough to reject the move. **There is no prize for finding out exactly how bad a bad move is.**

## 6. Our code

First, plain alpha-beta, our reference version in [pvs_test.go:38-48](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/pvs_test.go#L38-L48):

```go
	best := -Infinity
	for _, m := range moves {
		u := p.Make(m)
		score := -plainAlphaBeta(leaves, p, depth-1, ply+1, -beta, -alpha)
		p.Unmake(m, u)
		best, alpha = max(best, score), max(alpha, score)
		if alpha >= beta {
			break
		}
	}
	return best
```

Every idea so far is here: the negated score, the swapped window, the secured alpha and the cutoff. `Make` plays the move, and `Unmake` takes it back.

Now the real engine, `searchInOrder` in [negamax.go:77-110](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L77-L110). Look for the same skeleton:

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

**What you already know**

| Idea | Line |
|---|---|
| Start below every possible score | [80](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L80) |
| Play the move, take it back | [84](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L84), [91](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L91) |
| Negate the child's score, swap the window | [87](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L87) |
| Keep the best score | [95](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L95) |
| Raise alpha: we've secured more | [96-97](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L96-L97) |
| The cutoff | [100-102](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L100-L102) |

**What to ignore for now**

| Code | Lesson |
|---|---|
| `s.pv.update`: remembers the best line ([pv.go](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/pv.go)) | 5 |
| `order.next`: picks the most promising move next ([order.go](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/order.go)) | 6 |
| `recordCutoff`: learns from the cutoff ([negamax.go:145](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L145)) | 8 |
| `scoutBeta`, `searchesAgain`, `searchAgain`: a narrower window for later moves ([negamax.go:112-137](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L112-L137)) | 9 |
| `childDepth`, `reduced`: less depth for unlikely moves ([reductions.go](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/reductions.go)) | 13 |
| `skipRulesAt`, `skipMoves`, `quietsLeft`: moves not searched at all ([skips.go](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/skips.go)) | 14 |
| `s.aborted`: time ran out ([searcher.go](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/searcher.go)) | 15 |

Two details to notice:

- **Line 87 passes `-scout` where the plain version passes `-beta`.** For the first move they are the same number. For later moves the window is narrower still.
- **`best` and `alpha` are separate on purpose.** If a node fails low, alpha can't show how far short it fell, but `best` can. Returning `best` even when it lies outside the window is called **fail-soft**, and it gives the caller a tighter bound.

Around that loop sits `negamax` itself, [negamax.go:9-29](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L9-L29):

```go
func (s *Searcher) negamax(p *board.Position, depth, ply, alpha, beta int, onPrevious bool) int {
	if depth == 0 {
		return s.quiesce(p, ply, alpha, beta)
	}
	if score, done := s.enter(p, ply); done {
		return score
	}
	hit := s.tt.probe(p.Key())
	if score, cut := tableCutoff(p, hit, depth, ply, alpha, beta); cut {
		return score
	}
	s.assess(p, ply)
	if s.reverseFutilityPrunes(p, depth, ply, alpha, beta) {
		s.prunings.ReverseFutility[depth]++
		return beta
	}
	if score, cut := s.nullMove(p, depth, ply, alpha, beta); cut {
		return score
	}
	return s.moves(p, depth, ply, alpha, beta, onPrevious, hit.move())
}
```

Read it as a list of ways to avoid work:

- Depth 0 goes to quiescence ([quiesce.go](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/quiesce.go), lesson 3).
- The game may be over ([negamax.go:31-48](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L31-L48), lesson 2).
- The table may know the answer ([ttrules.go](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/ttrules.go), lesson 7).
- The position may be too good to need a search ([reversefutility.go](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/reversefutility.go) and [nullmove.go](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/nullmove.go), lessons 11 and 12).

If none applies, `moves` ([negamax.go:50-59](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax.go#L50-L59)) generates and orders the moves and runs the loop above. The loop calls `negamax` for each child, and that recursion builds the whole tree.

**Does it still give minimax's answer?** Alpha-beta and the narrower windows do, exactly. The shortcuts in lessons 11 to 14 give up that guarantee to search deeper.

## 7. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type these one at a time, and `quit` only at the end, because it stops a running search:

```
position fen 4r1k1/5ppp/2p5/3p4/8/8/5PPP/3Q2K1 w - - 0 1
go depth 2
```

Stone plays `f2f4` with a score of 155. Now take the pawn and look from Black's side:

```
position fen 4r1k1/5ppp/2p5/3p4/8/8/5PPP/3Q2K1 w - - 0 1 moves d1d5
go perft 1
go depth 1
```

`go perft 1` lists Black's 20 replies, and `go depth 1` says `mate 1` with `e8e1`. The score is positive because it is now Black's move. Stone finds the mate this time because this position is now the root, with a fully open window, so 1...cxd5 no longer causes a cutoff.

Then run two tests:

```
go test ./internal/search -run "TestAlphaBetaScoresMatchPlainMinimax|TestAMoveReachingBetaCutsOffItsSiblings" -v
```

The first, [TestAlphaBetaScoresMatchPlainMinimax](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax_test.go#L76), checks that our search matches plain minimax on a set of positions at depths 1 to 3. The second, [TestAMoveReachingBetaCutsOffItsSiblings](https://github.com/SuzerainY/stone-chess-go/blob/a591a5378a441c0ce4ebcc5d842c2463e48b81f3/internal/search/negamax_test.go#L140), checks that a move reaching beta stops the loop after one child.

## 8. Check your understanding

1. Search the small tree in the order C, B, A. What window does Black get at node B, and does B get a cutoff?
2. A node is called with alpha = -50 and beta = 20. Its first child returns 10 and its second returns -35. What happens after each, and what does the node return?
3. The search gave Qxd5 a score of -682, but it really allows mate in one. When would Stone need to look further than 1...cxd5?

### Answers

1. C is worth 10, so Black's window at B is (-∞, -10). The replies score -60, -20 and 40. Only 40 reaches -10, and it is the last reply, so the cutoff saves nothing.
2. The 10 becomes -10, which beats -50, so alpha rises to -10. The -35 becomes 35, which is at least 20, so that is a cutoff. The node returns 35.
3. When White's other moves are just as bad. If White had secured only -900, Black's beta would be 900. Then 682 is no cutoff, so Stone goes on and finds 1...Re1#. The search looks closer exactly when the difference could change its choice.

**Next:** [lesson 2](02-mate-stalemate-and-draws.md), how a line ends: why a mate in 2 scores higher than a mate in 5, and how Stone knows a position is drawn.
