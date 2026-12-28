# Learning Stone's search

A course on how Stone chooses a move, from negamax and alpha-beta to the whole search, taught with Stone's own Go code. It assumes you can read code and know chess, but not engine search terms: each lesson defines its terms the first time it uses them.

Each lesson answers one question, needs only the lessons before it, and ends with something to run and questions to check your understanding.

The lessons quote Stone's real code, not generic examples, because the details are where the engine's strength and its bugs live. Each lesson names the commit on `main` it was written at, and its code links are GitHub permalinks to that commit, by full hash. Refactors therefore never break a lesson or make a quote disagree with its link. When a later change makes a lesson's account of behaviour false, so that a reader would draw a wrong conclusion about Stone today or get an exercise result the text contradicts, the section it affects gets a dated **Since then** note naming the PR, with any code linked at that PR's merge commit on `main`, by full hash; the lesson's own quotes stay pinned. A figure measured at the lesson's commit says so ("at <commit>"), never "today". New line numbers, refactors, an aged bench count and features a lesson doesn't mention need no note. Each lesson names the functions it quotes, so they can be found in today's code by name.

## The big picture: one move through the search

1. **`Search`** sets the time budget and lists the legal moves.
2. **Iterative deepening** searches to depth 1, then 2, then 3. Each pass makes the next one cheaper.
3. **Aspiration windows** bet, from depth 5, that the score will land near the last one.
4. **`root`** orders the moves in the position on the board.
5. **`searchInOrder`**, the move loop, plays each move, asks `negamax` for its score, and takes it back.
6. **`negamax`** runs at every position below the root. It tries the cheap ways out first, then calls the move loop one level deeper.
7. **`quiesce`** takes over at depth 0 and plays out captures until the position is calm. Then it evaluates.
8. **Scores travel back up**, negated at each level.
9. **`complete`** reports the finished depth. Stone then goes deeper or plays the move.

## Lessons

| # | Lesson | The question it answers |
|---|---|---|
| 1 | [Negamax and alpha-beta](01-negamax-and-alpha-beta.md) | How can we skip most of the tree without changing the answer? |
| 2 | [Mate, stalemate and draws](02-mate-stalemate-and-draws.md) | What is a position worth when the game is over? |
| 3 | [Quiescence](03-quiescence.md) | Why can't we just evaluate at depth 0? |
| 4 | [Static exchange evaluation](04-static-exchange-evaluation.md) | Does this capture lose material? |
| 5 | [Iterative deepening and the best line](05-iterative-deepening-and-the-best-line.md) | Why search depth 1, 2, 3 instead of going straight to 10? |
| 6 | [Move ordering: captures](06-move-ordering-captures.md) | Which moves should we try first? |
| 7 | [Transposition table](07-transposition-table.md) | What if we've already searched this position? |
| 8 | [Killers and history](08-killers-and-history.md) | How do we rank moves that capture nothing? |
| 9 | [Principal variation search](09-principal-variation-search.md) | How cheaply can we prove the other moves are no better? |
| 10 | [Aspiration windows](10-aspiration-windows.md) | Can we guess the score first? |
| 11 | [The frame and reverse futility pruning](11-reverse-futility-pruning.md) | When is a position too good to need searching? |
| 12 | [Null move and zugzwang](12-null-move-and-zugzwang.md) | If I could pass and still be winning, must I search? |
| 13 | [Late move reductions](13-late-move-reductions.md) | Must every move be searched equally deep? |
| 14 | [Skipping moves: late move and SEE pruning](14-late-move-and-see-pruning.md) | Which moves need no search at all? |
| 15 | [Time and stopping](15-time-and-stopping.md) | When do we stop thinking? |
| 16 | [How we know it works](16-how-we-know-it-works.md) | How do we check a search that's allowed to be wrong? |
| 17 | [What we don't have yet](17-what-we-dont-have-yet.md) | What comes next, and why in that order? |

Lessons 1 to 10 find ways to do less work without changing the answer, apart from the transposition table, which can return a score from a deeper search or from another path to the same position (lesson 7). From lesson 11, the search starts taking risks: it skips things that might matter, in exchange for depth.
