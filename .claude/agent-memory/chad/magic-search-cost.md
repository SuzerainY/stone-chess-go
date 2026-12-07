---
name: magic-search-cost
description: Measured cost of searching for fancy magics at startup versus building from known factors, and lookup speed (PR 4, 2026-12-06)
metadata:
  type: project
---

Measured on the 5800X, go1.27.4, GOAMD64=v3, 2026-12-06 (PR 4, `feat/magic-bitboards`):
- **Searching for magics** with one sequential fixed-seed splitmix64 stream, sparse candidates (AND of 3) and a top-byte popcount filter of at least 6:
  - rooks: 995k trials (worst e1: 80k) at about 160 ns per trial, 161 ms;
  - bishops: 83k trials, 5.7 ms;
  - `newSliderTables`: median 183 ms.
- **Process startup** (`stone uci`, median of 21, 3 rounds): 36.5 ms without the tables, about 217 ms with them (+181 ms).
- **Building with known factors** (enumerate subsets, ray-walk, one fill per square): 1.1 ms.
- **Lookup** (`RookAttacks`/`BishopAttacks`): 2.55 ns/op, 0 allocations. About 13 instructions: SHRXQ, a masked index, and one nil-check TESTB on the table pointer.

- **Outcome (option A, decided 2026-12-06):** the factors are stored as data, and the slider tables are a value-typed package var instead of a pointer.
  - Startup: about 38 ms (+1.5 ms over no tables). Build: 1.2 ms.
  - Lookups: rook 2.43 ns, bishop 2.28 ns, against 2.59/2.54 through the pointer. The value form drops the pointer load and a nil-check TESTB; the base becomes a RIP-relative LEAQ.
  - Returning the 1 MB struct by value costs about 0.1 ms more at build than the pointer version did: an extra copy, and 2.1 MB allocated once.

**Why:** a failing trial already stops at its first destructive collision, so the cost is the number of trials, not the cost per trial. Only known factors remove it; the seed choice or the fill strategy won't.
**How to apply:** for slider-table startup cost, start from these numbers. Parallelising per square would still take at least about 13 ms of wall time (the e1 search alone) and the full CPU time.
