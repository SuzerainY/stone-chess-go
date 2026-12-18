# Lesson 7: The transposition table

**The question:** what if the search reaches a position it has already searched?

Written at commit `97069f0`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. Transpositions

A **transposition** is the same position reached by different move orders. 1.e4 e5 2.Nf3 Nc6 and 1.Nf3 Nc6 2.e4 e5 lead to the same board. A search tree is full of them: two moves that don't interact can be played in either order, and in endgames, where kings walk around, the same few positions come up again and again.

Searching each of them again from scratch is wasted work. The **transposition table (TT)** is a large memory of positions already searched: their best move, their score, and how deep they were searched. Before searching a node, Stone looks it up. Sometimes the stored result answers the node outright. Otherwise the stored move is still the best first guess.

You can watch it happen. Search one move order, then the other, without clearing the table in between:

```
ucinewgame
position startpos moves e2e4 e7e5 g1f3 b8c6
go depth 8
```

```
info depth 8 score cp 6 nodes 34295 nps 1805000 time 19 pv b1c3 g8f6 d2d4 f8d6 d4d5 c6e7 c1e3 e8g8
bestmove b1c3
```

(only the last line of the search is shown here), then:

```
position startpos moves g1f3 b8c6 e2e4 e7e5
go depth 8
```

```
info depth 1 score cp 24 nodes 29 nps 29000 time 0 pv b1c3
info depth 2 score cp 6 nodes 57 nps 57000 time 0 pv b1c3
info depth 3 score cp 6 nodes 85 nps 85000 time 0 pv b1c3
info depth 4 score cp 6 nodes 114 nps 114000 time 0 pv b1c3
info depth 5 score cp 6 nodes 146 nps 146000 time 0 pv b1c3
info depth 6 score cp 6 nodes 178 nps 178000 time 0 pv b1c3
info depth 7 score cp 6 nodes 344 nps 344000 time 0 pv b1c3
info depth 8 score cp 14 nodes 14698 nps 2449666 time 6 pv d2d4 e5d4 f3d4 g8f6 b1c3
bestmove d2d4
```

The second move order is the same position, so up to depth 7 the table answers almost at once: 344 nodes, where the first search needed 10,839 to finish depth 7. At depth 8 it still has to search, and with all it remembers it reaches a different verdict, 2.d4 instead of 2.Nc3. That is normal. A search that starts with a full table is not the same search as one that starts empty, which is why every exercise starts with `ucinewgame`: it clears the table.

## 2. What a stored score means

[Lesson 1](01-negamax-and-alpha-beta.md) showed that a score is not always exact. After a cutoff we only know a **bound**. So each entry stores its score together with what kind of score it is:

- **exact**: the score lay strictly inside the window, so it is the true value at that depth;
- **lower bound**: the node failed high, so the true value is *at least* the score;
- **upper bound**: the node failed low, so the true value is *at most* the score.

`boundOf` decides, from the window the node was *called* with, [ttrules.go:48-56](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/ttrules.go#L48-L56):

```go
func boundOf(best, alpha, beta int) bound {
	if best <= alpha {
		return upperBound
	}
	if best >= beta {
		return lowerBound
	}
	return exactBound
}
```

Take lesson 1's tree. From Black's side, its three nodes would be stored like this:

| Node | Window it was called with | Best score | Stored as |
|---|---|---|---|
| A | (−∞, +∞) | −30 | exact −30 |
| B | (−∞, −30) | −20, a cutoff | lower bound −20: Black gets at least −20 |
| C | (−∞, −30) | −10, a cutoff | lower bound −10 |

Now suppose the search reaches B again, by another route, needing the same depth or less. Can it use the entry? That depends on the new window, as `boundCuts` says, [ttrules.go:44-46](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/ttrules.go#L44-L46):

```go
func boundCuts(b bound, score, alpha, beta int) bool {
	return b == exactBound || b&lowerBound != 0 && score >= beta || b&upperBound != 0 && score <= alpha
}
```

- If Black's new window is (−∞, −30) again, "at least −20" is at least beta, −30. That is a cutoff, without searching a move.
- If the new window is (−∞, 0), "at least −20" doesn't settle whether B reaches 0. B must be searched. But the stored move, the reply that refuted White last time, is tried first.

An exact score cuts whatever the window. An upper bound cuts only when it is at or below alpha.

## 3. The code: probing and storing

Every main-search node below the root probes the table right after its draw checks, in `negamax`, [negamax.go:16-19](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L16-L19):

```go
	hit := s.tt.probe(p.Key())
	if score, cut := tableCutoff(p, hit, depth, ply, alpha, beta); cut {
		return score
	}
```

If there is no cutoff, `hit.move()` becomes the node's table move, ordered first ([lesson 6](06-move-ordering-captures.md)). After the move loop, `remember` stores the node's result, [negamax.go:71-75](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L71-L75):

```go
func (s *Searcher) remember(p *board.Position, m chess.Move, score, depth, ply, alpha, beta int) {
	if !s.aborted {
		s.tt.store(p.Key(), newRecord(m, toTable(score, ply), depth, boundOf(score, alpha, beta)))
	}
}
```

`alpha` and `beta` here are the values the node was called with, not the raised alpha of its loop. A search that was interrupted stores nothing, so a half-searched result never enters the table.

`tableCutoff` makes the decision, [ttrules.go:32-42](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/ttrules.go#L32-L42):

```go
func tableCutoff(p *board.Position, r record, depth, ply, alpha, beta int) (int, bool) {
	if r.depth() < depth || !trustsTable(p.Halfmove(), r.score()) {
		return 0, false
	}
	score := fromTable(r.score(), ply)
	return score, boundCuts(r.bound(), score, alpha, beta) && !p.Repeated()
}

func trustsTable(halfmove, stored int) bool {
	return halfmove < untrustedHalfmove && matePlies(stored) <= board.FiftyMovePlies-halfmove
}
```

Three conditions must hold for a cutoff:

1. **Deep enough:** the entry was searched to at least the depth this node needs. A depth-3 result can't stand in for a depth-6 search.
2. **Trusted** (`trustsTable`): see section 5.
3. **The bound fits the window** (`boundCuts`), and the position is not a repetition (`Repeated`): section 5 again.

Two places use the table differently:

- **The root** probes it only for a move, at [searcher.go:117](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/searcher.go#L117), and never cuts: it must always search and return a move. It stores its result like any node.
- **Quiescence** neither probes nor stores.

A cutoff also ends the principal variation at that node, which is why lesson 5's PV at depth 9 was only three moves long.

## 4. Mate scores move with the node

[Lesson 2](02-mate-stalemate-and-draws.md)'s mate scores count plies from the root. But the same position can sit at different plies on different paths. So a mate score is stored as its distance from the *node*, and read back as a distance from the *new* root path, [ttrules.go:7-23](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/ttrules.go#L7-L23):

```go
func toTable(score, ply int) int {
	return score + mateShift(score, ply)
}

func fromTable(stored, ply int) int {
	return stored - mateShift(stored, ply)
}

func mateShift(score, ply int) int {
	if score >= MateBound {
		return ply
	}
	if score <= -MateBound {
		return -ply
	}
	return 0
}
```

By hand: a node at ply 4 finds that its side mates at ply 5, a score of 32,000 − 5 = 31,995.

- `toTable(31995, 4)` stores 31,995 + 4 = **31,999**: "mate one ply from this node".
- Later the same position turns up at ply 2. `fromTable(31999, 2)` gives 31,999 − 2 = **31,997**: mate at ply 3 from the root. That is correct, since the mate is still one ply beyond the node.

Scores below `MateBound` are stored as they are.

## 5. When the table can't be trusted

The key, from [lesson 2](02-mate-stalemate-and-draws.md), describes the board: the pieces, the side to move, castling and en passant. It leaves out two things that can change a score: the halfmove clock, and the game's history of positions. In the example of section 1, the two move orders reach the same key with different halfmove clocks, 2 and 0.

So the table refuses a cutoff in three cases:

- **The clock is at 90 or more.** Close to the fifty-move rule, the same board can be a win at one clock and a draw at another.
- **A stored mate lies further away than the fifty-move rule allows from this clock** (`matePlies` against `FiftyMovePlies − halfmove`).
- **The position has occurred before**, in the game or in the search (`p.Repeated()`). Its stored score may have been found on a path where no repetition existed. According to the package notes, [doc.go:414-420](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/doc.go#L414-L420), a perpetual check once scored as lost at depth 5 without this rule, through the root's own entry, reached again in the tree.

In all three cases the stored move is still ordered first. Only the score is distrusted.

## 6. How the table is stored

The table is one big array, sized by the UCI option `Hash` in megabytes, 16 by default. The layout, from `tt.go`, [tt.go:43-77](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/tt.go#L43-L77):

- An **entry** is two 64-bit words: the full key, and a **record** that packs the move (bits 0 to 15), the score as a 16-bit number (16 to 31), the depth (32 to 39), the bound (40 and 41) and the generation (42 to 63). `newRecord` packs all but the generation, which `put` adds when the entry is written.
- A **bucket** is four entries, 64 bytes: one cache line, so a lookup reads memory once. 16 MB hold 262,144 buckets, a little over a million entries.
- A key picks its bucket with its high bits, as the top half of key × bucket count (`bits.Mul64`). That spreads keys evenly over any number of buckets. `probe` then checks the four entries for the full key.

Storing the full key means two positions that merely share a bucket are never confused. Two different positions with the *same* 64-bit key are possible, but extremely rare. Even then, the stored move can never be played unless it is legal, because ordering only raises the key of a generated move (lesson 6).

### Which entry to replace

A bucket holds four entries, so storing a fifth position means throwing one away. `store` and its helpers decide, [tt.go:105-144](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/tt.go#L105-L144):

```go
func (t *table) store(key uint64, r record) {
	b := t.bucket(key)
	if i, ok := t.find(b, key); ok {
		t.update(&b[i], r)
		return
	}
	t.put(&b[t.victim(b)], key, r)
}

func (t *table) update(e *entry, r record) {
	if t.keeps(*e, r) {
		return
	}
	if r.move() == noMove {
		r |= record(e.data.move())
	}
	t.put(e, e.key, r)
}

func (t *table) keeps(old entry, r record) bool {
	return old.data&generationMask == t.generation && old.data.depth() >= r.depth()+keptDepthMargin &&
		r.bound() != exactBound
}

func (t *table) victim(b *bucket) int {
	lowest := 0
	for i := 1; i < len(b); i++ {
		if t.worth(b[i]) < t.worth(b[lowest]) {
			lowest = i
		}
	}
	return lowest
}

func (t *table) worth(e entry) int {
	if !t.live(e) {
		return vacantWorth
	}
	return e.data.depth() - agePenalty*t.age(e)
}
```

- **The same position is already there:** it is overwritten, unless the old entry is from this search, at least 4 plies deeper, and the new result is only a bound (`keeps`). A deep result is worth more than a shallow bound. If the new result has no move, a fail low, the old move is kept.
- **A new position:** the entry with the lowest **worth**, its depth less 8 times its age, is replaced; of entries of equal worth, the first in the bucket. An empty or stale entry is replaced first.

### Generations: aging and clearing in an instant

Each `Search` calls `advance`, which adds one to the table's **generation**. Every entry is stamped with the generation it was stored in, so its **age** is the number of searches since then. Entries from earlier moves of the same game stay usable, which is why section 1's second search was so fast, but old ones lose worth and get replaced first.

`ucinewgame` calls `NewGame`, which clears the table by starting a new generation and moving its **floor** up to it, [tt.go:146-168](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/tt.go#L146-L168). Every older entry is then dead at once, without touching a byte of the array. That matters for the roadmap's Phase 5, which labels training positions with many small searches, each starting from a cleared table.

## 7. The table that wins an ending

White to move: `8/k7/3p4/p2P1p2/P2P1P2/8/8/K7 w - - 0 1`

```
8  . . . . . . . .
7  k . . . . . . .
6  . . . p . . . .
5  p . . P . p . .
4  P . . P . P . .
3  . . . . . . . .
2  . . . . . . . .
1  K . . . . . . .
   a b c d e f g h
```

This is a famous king-and-pawn ending, from Lasker and Reichhelm in 1901, number 70 in Fine's *Basic Chess Endings*. White wins only with 1.Kb1!, and the point, winning a black pawn, lies far beyond the horizon of a plain search. But the kings shuffle among few squares, so nearly every position is a transposition of another, and the table collapses the tree.

```
ucinewgame
position fen 8/k7/3p4/p2P1p2/P2P1P2/8/8/K7 w - - 0 1
go depth 24
```

The lines from depth 18 on, shortened here after the first moves of each PV:

```
info depth 18 score cp 168 nodes 18916 ... pv a1b2 a7b8 b2c3 b8b7
info depth 19 score cp 168 nodes 23662 ... pv a1b2 a7a8 b2c2 a8b8 c2d3 b8c7 d3c4
info depth 20 score cp 213 nodes 34675 ... pv a1b1 a7b7 b1c1 b7c7 c1d1 c7d7 ...
...
info depth 24 score cp 338 nodes 271097 ... pv a1b1 a7b7 b1c1 b7c7 c1d1 c7d7 ...
bestmove a1b1
```

Stone finds 1.Kb1 at depth 20, after under 35,000 nodes. In a one-off test at commit `97069f0`, not kept in the repository, a build with the table switched off searched 30 million nodes, reached only depth 21, and still played 1.Kb2. [TestFine70IsWonWithinItsNodeBudget](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/ttrules_test.go#L140) checks that, with the table, Stone plays 1.Kb1 with a score of at least 250 within 2.5 million nodes.

### What to ignore for now

| Code | Lesson |
|---|---|
| Reverse futility and null-move cutoffs, which store nothing | 11, 12 |
| `ResizeHash` and the `Hash` option's limits | the UCI package |
| `wipe`, after about four million searches | a rare edge case |

## 8. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end. The `nps` and `time` figures depend on the machine.

1. Run section 1's two move orders, then run the second order again after `ucinewgame`. With a cleared table, it takes the same 34,295 nodes as the first.
2. Run Fine 70, as in section 7.
3. Run the table's tests:

```
go test ./internal/search -run "TestBucketIsOneCacheLineOfFourTwoWordEntries|TestMateScoresAreStoredFromTheNodeAndReadFromTheRoot|TestBoundsCutOnlyOnTheirSideOfTheWindow|TestTableNeverHidesAThreefoldRepetition|TestFine70IsWonWithinItsNodeBudget" -v
```

```
=== RUN   TestBucketIsOneCacheLineOfFourTwoWordEntries
--- PASS: TestBucketIsOneCacheLineOfFourTwoWordEntries (0.00s)
=== RUN   TestMateScoresAreStoredFromTheNodeAndReadFromTheRoot
--- PASS: TestMateScoresAreStoredFromTheNodeAndReadFromTheRoot (0.00s)
=== RUN   TestBoundsCutOnlyOnTheirSideOfTheWindow
--- PASS: TestBoundsCutOnlyOnTheirSideOfTheWindow (0.00s)
=== RUN   TestTableNeverHidesAThreefoldRepetition
--- PASS: TestTableNeverHidesAThreefoldRepetition (0.01s)
=== RUN   TestFine70IsWonWithinItsNodeBudget
--- PASS: TestFine70IsWonWithinItsNodeBudget (0.58s)
PASS
```

**Find it in today's code.** Find where a main-search node decides whether a table entry answers it. Is it still the three conditions of section 3, in the same order?

## 9. Check your understanding

1. An entry says "lower bound 50, depth 6". A node needs depth 5, with the window (20, 40). Does it cut off? And with the window (60, 80)?
2. A node at ply 3 stores a score of −31,995: its side is mated at ply 5 from the root. What is stored, and what is read back when the same position turns up at ply 7?
3. Why is the stored move still used when the score can't be trusted?

### Answers

1. With (20, 40), yes: the true value is at least 50, which is at least beta, 40. The node returns 50 at once. With (60, 80), no: "at least 50" doesn't say whether it reaches 60. The node is searched, with the stored move first.
2. `toTable(−31995, 3)` = −31,995 − 3 = −31,998: "mated two plies from this node". At ply 7, `fromTable(−31998, 7)` = −31,998 + 7 = −31,991: mated at ply 9, still two plies beyond the node.
3. A move that was best, or refuted the opponent, in this position is still very likely to be good, even if the clock or the game's history makes its old score unreliable. Ordering it first costs nothing and keeps the cutoffs early.

**Next:** [lesson 8](08-killers-and-history.md), killers and history: how Stone ranks the quiet moves.
