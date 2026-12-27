---
name: search-tests
description: Traps in testing the search - oracles, equivalent mutants, stop tests, fixtures that pruning breaks
metadata:
  type: project
---

- **Cap every stop test by nodes** (20M is about 2 s) and assert the count stays below the cap, or a broken stop hangs the run.
- **Depth 1 always completes**, so an ordering bug makes node tests slow before they fail: inverted MVV-LVA searched 1.1 billion nodes on Kiwipete. Run ordering mutants with `-run` on one test.
- **Pruning shrinks trees below what timing tests assume.** Tests that need a node past the first poll, or an iteration that more than doubles the count, have had to move to a deeper depth or larger position after SEE and after LMP. Treat that as a fixture change only after checking the search is right.
- **Equivalent mutants:** in fail-soft search, `score <= alpha` against `<`, and `score <= best` against `<`, change nothing alone. `see` at thresholds -1 and 0 is the same, because every value is a multiple of 100.
- **`alpha >= beta` against `>`** survives every score oracle. Call `moves` with the window (v-1, v) and count the child nodes.
- **An aborted child's score must not start a re-search:** it adds a node past the poll and breaks exact node limits.
- **The minimax oracle holds only with the pruning rules off, and differs from a search with the table** once deeper entries cut, at about depth 5. Unpruned quiescence never finishes on busy positions, so use few pieces.
- **Any new cutoff can return a score from another path.** The TT first broke a perpetual through the root's own entry, stored before the repetition existed. Run the perpetual tests over a range of depths with one Searcher.
- **An exchange oracle with a huge king value is wrong:** king takes king leaves a positive balance. Use the explicit rule that the king captures only when nothing can recapture.
- **Usable zugzwang positions** came from comparing random king-and-pawn positions with and without the guard, then confirming with a reference engine.
- **A mate row is proven for that suite only.** Say "mates in 1 to 3", not "every mate".
- **Weight refits move fixtures that look eval-free** (2026-12-18: node bounds, file-symmetric ties, a depth-1 square). Build ties from mates or draws, which no weight can move.
- **Near ties flip with the tree.** Before calling a lost regression entry a fault, search it with more nodes in both builds.
- **The bench is blind to what it never reaches** (2026-12-22): with every position at clock 0, no node passed clock 40 and the fifty-move scale left the count unchanged. The fix was a bench position at clock 60 plus a test pinning it. Before trusting the count for a new rule, check the bench reaches the rule's range (a throwaway counter in `enter` takes a minute).
