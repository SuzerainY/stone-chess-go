---
name: eval-cost
description: Measured cost of the Phase 2 evaluation (54 ns), what moved it, fifty-move scale +1 ns, incremental trade-off
metadata:
  type: project
---

Phase 2 evaluation (PR 4, feat/eval, 2026-12-06), GOAMD64=v3, 6,699 positions two plies deep:
- Evaluate 54.4 ns median, 0 allocs. pprof: table sum loop about 62%, a separate phase loop was 20%.
- Folding the phase (popcount × weight) into the table-sum pass saved 4.9 ns (58.2 to 53.3, interleaved). A second pass over 12 bitboards costs about 12 ns even with native POPCNT.
- Prototype of the bare tapered PST: 34 ns. GenerateLegal on similar positions: 152 ns. Make/unmake: 18.4 ns. So evaluation is about 20% of an evaluated node's time.
- Incremental MG/EG in board was estimated at +12-14% NPS but rejected: the values would sit below eval, and the NNUE accumulator in Phase 5 is the incremental design. Packing MG/EG into one int32 is the open `perf` candidate.

Mutation pitfall: adding the same term to both MG and EG before the taper equals adding it after (it differs only where truncation crosses zero), so "tapered vs untapered" mutants must add to one phase only.

**Why:** eval cost decides the search's NPS until NNUE. These are the baseline numbers for any eval `perf` PR.
**How to apply:** compare any eval change against 54 ns on this sample; measure interleaved. See [[movegen-cost]], [[make-unmake-cost]].

The fifty-move scale (score × (200 − min(clock, 100)) / 200, inlined, one imul plus a magic-number division) costs about 1 ns: 54.2 against 53.2 ns, medians of 5 (2026-12-10). Bench NPS 7.11 against 7.22 Mnps with different trees, within placement noise.
