---
name: go-test-pitfalls
description: go test traps met in PR 8b/9 — -run with no match exits 0, t.Helper cost in hot recursion, per-node vs per-move snapshots
metadata:
  type: project
---

- `go test -run '^TestName$' ./pkg` exits 0 when no test matches, with only the warning "no tests to run". A CI step that targets one test passes silently if the test is renamed, or if it runs on a branch where the test doesn't exist yet. PR 9 nearly ran on main before 8b had merged. Guard it with `go test -list '^TestName$' ./pkg | grep -qx TestName` (see `make perft-deep`).
- `t.Helper()` walks the runtime call stack on every call. It does not belong in a recursive walk over millions of nodes, so leave it out of hot test recursion and put the move or FEN in the failure message instead.
- An exact make/unmake check needs one Position snapshot per node, not one per move, because every move of a node must restore the same parent. With the 2,256-byte Position this halves the copies. The perft checked walk to the leaves costs about 77 ns per leaf (2.70 s for about 35M leaves, before the four largest positions were lowered by one ply).

**Why:** these cost real time or produced false passes this session.
**How to apply:** for any CI step or Makefile target that names a test, add the `-list` guard. Check hot test helpers for `t.Helper` and per-move copies before blaming production code for slow tests.
- Mutation testing: a mutant that doesn't compile (for example "unused variable u" after deleting `p.Unmake(m, u)`) shows 0 `--- FAIL` lines. Count build failures as not killed, and rewrite the mutant so it compiles (`_ = u`). In `perl -pi` (line mode), a pattern ending in `\n` matches every line with that text, so it can change more lines than intended. Use `-0pi` with surrounding context, or the Edit tool.
- A fuzz property found a real board defect (uint16 clock wrap) on its seeds before any mutation ran. Seed fuzz corpora with values at the edges of each type (65535 clocks), not only realistic inputs.
- Work that leaves no trace, such as make/unmake inside perft, can't be checked by counts alone: a bulk-count shortcut survives as a mutant. Fingerprint it with a wrapping sum of the incremental keys (one add per leaf, measured 30.08 vs 30.00 Mnps, which is noise) and compare against computeHash over the oracle's moves. Use a sum, not XOR (Murphy): transpositions reach a leaf twice, and XOR cancels such pairs.
- **A fuzz run stuck at "execs: N (0/sec)"** means the target hangs on some input; it isn't slow. In the PGN lexer it was a zero-width token: a delimiter with no handler (a stray `}`). Every branch of a lexer loop must advance (2026-12-07, internal/notation).
