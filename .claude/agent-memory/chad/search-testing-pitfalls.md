---
name: search-testing-pitfalls
description: Search test lessons — stop tests need a node cap, event waits not sleeps in UCI tests, which alpha-beta mutants are equivalent, triangular PV zero value, measured core NPS
metadata:
  type: project
---

- Any test that relies on Stop to end a search with no depth or node limit hangs forever when the stop is broken, and a mutation run hangs with it. Give every such test a node cap far above what a working stop reaches (20M nodes is about 2 s at 11 Mnps; a working stop at 50 ms is about 0.5M) and assert `Nodes < cap`. Run mutants with `go test -timeout`.
- Fail-soft alpha-beta that tracks `best`: changing `score <= alpha` to `<` is an equivalent mutant, and so is `score <= best` to `<`. At the full-window root `best == alpha`, so ties are caught by the best check first; elsewhere the change only affects lines of failing nodes. Only the two together change the root (tie keeps the last move). Mirrored knights `4k3/8/8/8/8/8/8/1N2K1N1 w` tie at depth 1 (b1c3 = g1f3) because the PSTs are file-symmetric.
- `alpha >= beta` to `>` survives every score oracle. Kill it by calling `moves` with window (v-1, v) where v is the first move's score and asserting exactly one child node.
- A triangular PV table that slices `[ply+1 : ply+1+len]` from a stored end index panics on the zero value; store a count per ply instead.
- UCI tests that sleep then assert fail on a loaded machine (2026-12-09: depth 128 on bare kings not done in 100 ms). Wait on the event instead (`run.done`, or poll the output for a line, bounded at 10 s) so correct code passes under any load. Asserting that something does *not* happen (no bestmove before stop) still needs a bounded watch; make it a `select` on `run.done` vs `time.After`, so on correct code it can only pass and only a starved mutant slips through.
- Core search with no qsearch, TT or ordering beyond the PV move: 11.0 Mnps median (GOAMD64=v3, depth 4 on the six perft suite positions, Ryzen 5800X).

**Why:** the hung mutant run and the two surviving mutants cost time in PR 5.
**How to apply:** when adding search features with stop or time limits, cap tests by nodes; when a cutoff or tie-break mutant survives, write a direct test on `moves` rather than another score oracle. Related: [[go-test-pitfalls]], [[eval-cost]].
