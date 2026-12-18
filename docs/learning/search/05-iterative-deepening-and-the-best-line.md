# Lesson 5: Iterative deepening and the best line

**The question:** why search depth 1, then 2, then 3, instead of going straight to depth 10?

Written at commit `97069f0`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. Deepening one ply at a time

**Iterative deepening** means searching the root to depth 1, then again to depth 2, then 3, and so on, until the time or the depth limit runs out. Each pass is an **iteration**.

At first sight this wastes work: depth 10 searches everything depth 9 searched, and more. But it pays for itself, for two reasons.

- **Time.** A game has a clock, and nobody knows in advance how deep the search can go before the move is due. With iterative deepening, a finished depth is always ready. When time runs out in the middle of depth 12, Stone plays the move from depth 11. A single search straight to depth 12 would have nothing to play if it were stopped early.
- **Order.** [Lesson 1](01-negamax-and-alpha-beta.md) showed that alpha-beta saves most when the best move is searched first. The previous iteration has just told us which moves were best, all along its main line. Searching those first gives the next iteration early cutoffs almost everywhere that matters.

And the shallow iterations are usually cheap. The tree grows several times over with each ply, so the depths before the last tend to cost less than the last one, or about the same. That is a tendency, not a rule: in section 2, depths 1 to 8 together cost less than depth 9, but depth 10 cost only a third of depths 1 to 9.

## 2. The best line

Each iteration produces more than a score. It produces the **principal variation (PV)**: the line of best play for both sides, as the search sees it. "Principal variation" is the engine name for what a player would call the main line.

From the starting position, `go depth 10` reports one line per finished depth (after `ucinewgame`, as section 6 explains):

```
info depth 1 score cp 24 nodes 26 nps 26000 time 0 pv b1c3
info depth 2 score cp 10 nodes 123 nps 123000 time 0 pv b1c3 b8c6
info depth 3 score cp 24 nodes 353 nps 353000 time 0 pv b1c3 b8c6 g1f3
info depth 4 score cp 10 nodes 762 nps 762000 time 1 pv b1c3 b8c6 g1f3 g8f6
info depth 5 score cp 6 nodes 2245 nps 1122500 time 2 pv b1c3 b8c6 g1f3 g8f6 d2d4
info depth 6 score cp 10 nodes 3328 nps 1664000 time 2 pv b1c3 b8c6 g1f3 g8f6 d2d4 d7d5
info depth 7 score cp 6 nodes 10513 nps 1314125 time 8 pv b1c3 b8c6 g1f3 g8f6 d2d4 d7d5 c1e3
info depth 8 score cp 10 nodes 14825 nps 1482500 time 10 pv b1c3 b8c6 g1f3 g8f6 d2d4 d7d5 c1e3 c8f5
info depth 9 score cp 19 nodes 62847 nps 1963968 time 32 pv e2e4 b8c6 g1f3
info depth 10 score cp 14 nodes 83929 nps 2208657 time 38 pv e2e4 b8c6 g1f3 d7d5 e4d5 d8d5 b1c3 d5e6 f1e2 g8f6
bestmove e2e4
```

Four things to notice:

- **The node counts are running totals.** Depth 9 alone took 62,847 − 14,825 = 48,022 nodes, and depth 10 only 83,929 − 62,847 = 21,082. All of depths 1 to 8 together cost 14,825, less than depth 9 alone.
- **The move can change.** Up to depth 8, Stone plays 1.Nc3. At depth 9 it finds 1.e4 better, and keeps it.
- **The score swings** between odd and even depths at first: 24, 10, 24, 10. With an odd depth, White makes one more move in the line than Black, and only captures answer White's last move, so the score tends to lean White's way. This odd-even effect is common to alpha-beta engines, but it is only a tendency. Stone's evaluation gives the side to move a small bonus (lesson 1), which pulls the other way, and at depths 5 to 8 the odd depths score lower here: 6, 10, 6, 10.
- **The depth-9 line is only three moves long.** A line can end early when the search reuses a stored result instead of searching on. That is the transposition table of [lesson 7](07-transposition-table.md).

### Does iterative deepening really save work?

Here is a one-off measurement at commit `97069f0`, from a test that isn't kept in the repository. It compares searching straight to a depth, with a fully open window and a fresh table, against `Search` deepening one ply at a time:

| Position | Depth | Straight to the depth | Iterative deepening, all depths |
|---|---|---|---|
| Starting position | 10 | 250,043 nodes | 83,929 nodes |
| `r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10` | 10 | 453,411 nodes | 181,982 nodes |
| "Kiwipete", `r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1` | 10 | 352,175 nodes | 628,904 nodes |

In two positions, all ten iterations together cost well under half of one direct search. In the third, Kiwipete, a sharp test position full of tactics, they cost more. So it doesn't always save nodes. But even there it buys the other benefit, a move ready at every moment. Every serious engine deepens this way.

## 3. The code: the deepening loop

`Search` is where a search starts, [searcher.go:86-108](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/searcher.go#L86-L108):

```go
func (s *Searcher) Search(p *board.Position, limits *Limits) Result {
	s.limits, s.nodes, s.aborted, s.previous.length = *limits, 0, false, 0
	s.cutoffs, s.researches, s.reduced, s.prunings = Cutoffs{}, Researches{}, Reductions{}, Prunings{}
	s.widenings = Widenings{}
	s.clearKillers()
	s.budget = s.limits.Time.budget(eval.Phase(p))
	s.tt.advance()
	p.GenerateLegal(&s.rootMoves)
	var result Result
	for depth := 1; depth <= min(s.limits.Depth, MaxPly); depth++ {
		s.polling = depth >= firstPolledPly
		score := s.searchDepth(p, depth, result.Score)
		if s.aborted {
			break
		}
		result = s.complete(depth, score)
		if s.settled(p, score) || s.overdue(s.budget.soft/2) {
			break
		}
	}
	result.Nodes = s.nodes
	return result
}
```

Line by line:

- Lines 87 to 93 reset the counters and the previous line, set the time budget, and generate the root's legal moves once.
- The loop runs `depth` from 1 to the depth limit, never past `MaxPly`.
- `searchDepth` searches one depth. It is given `result.Score`, the last finished depth's score, which lesson 10's aspiration windows use.
- If the search was stopped in the middle (`s.aborted`), that depth is thrown away, and `result` still holds the last finished one.
- Otherwise `complete` records the depth, and the loop decides whether to start another (lesson 15).

`complete`, [searcher.go:126-135](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/searcher.go#L126-L135):

```go
func (s *Searcher) complete(depth, score int) Result {
	line := s.pv.line()
	s.previous.keep(line)
	s.report(Info{Depth: depth, Score: score, Nodes: s.nodes, PV: line})
	var best chess.Move
	if len(line) > 0 {
		best = line[0]
	}
	return Result{Best: best, Score: score, Depth: depth}
}
```

It takes the PV from the table, keeps a copy for the next iteration, reports it, and the PV's first move becomes the best move.

`searchDepth` in [aspiration.go:53-58](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/aspiration.go#L53-L58) is where the root is called. Up to depth 4 it searches the root with the full window, (−`Infinity`, +`Infinity`). From depth 5 it may use a narrower one, which is lesson 10's subject.

```go
func (s *Searcher) searchDepth(p *board.Position, depth, last int) int {
	if !s.windows.narrows(depth, last) {
		return s.root(p, s.rootMoves.Moves(), depth, -Infinity, Infinity)
	}
	return s.searchWindows(p, depth, &window{rules: s.windows, centre: last})
}
```

## 4. Building the line: the triangular table

How does the search know the whole line, not just the first move? Each node keeps the best line *from itself*, and a parent copies its child's line in behind its own move. The table that does this is `pvTable`, [pv.go:5-22](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/pv.go#L5-L22):

```go
type pvTable struct {
	moves [MaxPly + 1][MaxPly + 1]chess.Move
	count [MaxPly + 1]int
}

func (t *pvTable) clear(ply int) {
	t.count[ply] = 0
}

func (t *pvTable) update(ply int, m chess.Move) {
	t.moves[ply][ply] = m
	child := t.moves[ply+1][ply+1 : ply+1+t.count[ply+1]]
	t.count[ply] = 1 + copy(t.moves[ply][ply+1:], child)
}

func (t *pvTable) line() []chess.Move {
	return t.moves[0][:t.count[0]]
}
```

- `moves[ply]` is the best line found so far at the node at that ply, starting at index `ply`. `count[ply]` is its length.
- `clear(ply)` empties a node's line. `enter` calls it when a node starts, and so does `root`.
- `update(ply, m)` is called when move `m` raises alpha at the node at that ply: in `searchInOrder`, at [negamax.go:98](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L98). It writes `m`, then copies the child's line behind it.
- `line()` is the root's line.

Only the row for ply *p* and the entries from *p* on are used, so the table is a triangle, hence the name. Here is a three-ply line, a, b, c, built bottom-up. By the time each node's `update` runs, its child has already finished:

| Step | Node | Move raising alpha | Child's line | This node's line |
|---|---|---|---|---|
| 1 | ply 3 | (a quiescence node: adds nothing) | | empty |
| 2 | ply 2 | c | empty | c |
| 3 | ply 1 | b | c | b c |
| 4 | root | a | b c | **a b c** |

Quiescence nodes clear their line on entry but never call `update`, so captures past the horizon don't appear in the PV. A line can also end early at a draw, a mate, or a node answered from the transposition table.

## 5. Searching the old line first

After each depth, `complete` keeps the line in `previousPV`, [pv.go:24-38](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/pv.go#L24-L38):

```go
type previousPV struct {
	moves  [MaxPly]chess.Move
	length int
}

func (v *previousPV) keep(line []chess.Move) {
	v.length = copy(v.moves[:], line)
}

func (v *previousPV) moveAt(ply int, onPrevious bool) chess.Move {
	if !onPrevious || ply >= v.length {
		return noMove
	}
	return v.moves[ply]
}
```

`moveAt(ply, onPrevious)` gives the old line's move for a ply, but only to a node that lies *on* that old line. That is what the flag `onPrevious` says, and it is passed down the tree:

- The root is always on the line: `root` passes `true` to `orderMoves`, [searcher.go:117](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/searcher.go#L117).
- A child is on the line only if the move that led to it is the old line's move at its parent: `m == pv` in `searchInOrder`, at [negamax.go:87](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L87).

`orderMoves` asks for that move and passes it to the move ordering, [negamax.go:61-69](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L61-L69):

```go
func (s *Searcher) orderMoves(
	p *board.Position, moves []chess.Move, ply int, onPrevious bool, tableMove chess.Move,
) (*moveOrder, chess.Move) {
	pv := s.previous.moveAt(ply, onPrevious)
	order := &s.frames[ply].order
	quiet := s.quietOrderAt(p, ply)
	order.fill(p, moves, pv, tableMove, &quiet)
	return order, pv
}
```

The ordering puts the old PV move first, or second if the transposition table suggests a different one ([lesson 6](06-move-ordering-captures.md)). So the new iteration first searches the whole old main line, and alpha is good from the very first leaf. Every other move then only has to be shown to be no better, which is where the cutoffs come from.

Why only on the line? At ply 3 of another line, the old PV's ply-3 move belongs to a different position. It might not even be legal there. The ordering only raises the key of a generated legal move equal to it, so it can never play an illegal move, but outside the line it would mostly be noise.

### What to ignore for now

| Code | Lesson |
|---|---|
| `s.tt.advance()`, `s.tt.probe` and the table move | 7 |
| `s.clearKillers()` | 8 |
| `searchDepth`'s narrow windows, `searchWindows` | 10 |
| `s.budget`, `s.polling`, `s.aborted`, `s.settled`, `s.overdue` | 15 |
| `s.cutoffs`, `s.researches` and the other counters | 16 |

## 6. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end. Type `ucinewgame` before each new `position`: Stone keeps its transposition table and move history from one search to the next, so without it the node counts can differ from those shown. The `nps` and `time` figures depend on the machine.

```
ucinewgame
position startpos
go depth 10
```

The output is in section 2. When `bestmove` has appeared, search again *without* `ucinewgame`. (A new `go` stops a search that is still running, so wait for the first to finish.)

```
go depth 10
```

```
info depth 1 score cp 24 nodes 22 nps 22000 time 0 pv b1c3
info depth 2 score cp 14 nodes 70 nps 70000 time 0 pv e2e4
info depth 3 score cp 14 nodes 99 nps 99000 time 0 pv e2e4
info depth 4 score cp 14 nodes 129 nps 129000 time 0 pv e2e4
info depth 5 score cp 14 nodes 159 nps 159000 time 0 pv e2e4
info depth 6 score cp 14 nodes 189 nps 189000 time 0 pv e2e4
info depth 7 score cp 14 nodes 215 nps 215000 time 0 pv e2e4
info depth 8 score cp 14 nodes 245 nps 245000 time 0 pv e2e4
info depth 9 score cp 14 nodes 276 nps 276000 time 0 pv e2e4
info depth 10 score cp 14 nodes 1055 nps 1055000 time 0 pv e2e4
bestmove e2e4
```

From depth 2 on, each root move leads to a position the first search left in the transposition table, searched to depth 9, so most are answered at once: 1,055 nodes in all. The PV is one move long, because a node answered from the table adds nothing to the line. Lesson 7 explains it.

The tests for this lesson:

```
go test ./internal/search -run "TestPVUpdateCopiesTheChildLineBehindTheMove|TestPreviousPVGivesItsMoveOnlyAlongThePV|TestSearchReportsEachCompletedDepthInOrder|TestPrincipalVariationIsLegalAndStartsWithTheBestMove" -v
```

```
=== RUN   TestPreviousPVGivesItsMoveOnlyAlongThePV
--- PASS: TestPreviousPVGivesItsMoveOnlyAlongThePV (0.00s)
=== RUN   TestPVUpdateCopiesTheChildLineBehindTheMove
--- PASS: TestPVUpdateCopiesTheChildLineBehindTheMove (0.00s)
=== RUN   TestSearchReportsEachCompletedDepthInOrder
--- PASS: TestSearchReportsEachCompletedDepthInOrder (0.00s)
=== RUN   TestPrincipalVariationIsLegalAndStartsWithTheBestMove
--- PASS: TestPrincipalVariationIsLegalAndStartsWithTheBestMove (0.01s)
PASS
```

**Find it in today's code.** Find where the root's previous best line is kept between iterations, and where a node decides whether it lies on that line. Search for `previousPV` and `onPrevious`.

## 7. Check your understanding

1. In the starting-position output, how many nodes did depths 1 to 9 cost together, and how many did depth 10 alone cost?
2. A search is stopped by the clock halfway through depth 12. Which move does Stone play, and why not the best move found so far in depth 12?
3. The old PV is a, b, c, d. At ply 2 of the new iteration, the node reached by a, then a different reply e, is searching. Does it get the old PV's ply-2 move, c, as its first move?

### Answers

1. The counts are running totals, so depths 1 to 9 cost 62,847, and depth 10 alone 83,929 − 62,847 = 21,082.
2. The move from depth 11, the last finished depth. An unfinished depth is thrown away, because its best move so far has only been compared with some of the root moves, and other moves may not have been searched at all. (The roadmap's Phase 4 records a test of playing the unfinished depth's better move: it changed the move too rarely for a test to show a gain, and was dropped.)
3. No. That node was reached by e, not by the old line's b, so `onPrevious` is false there, and `moveAt` returns no move. c was best after a and b, not after a and e.

**Next:** [lesson 6](06-move-ordering-captures.md), move ordering: which moves to try first, and how Stone ranks captures.
