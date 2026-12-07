---
name: movegen-cost
description: PR 8a measurements (Between table vs magic-computed, GenerateLegal ns/position) and the perf candidates that wait until after the PR 12 perft speed baseline
metadata:
  type: project
---

Measured on 2026-12-06 (PR 8a, cc21091; Ryzen 7 5800X, GOAMD64=v3, medians of 5):
- `chess.Between` from a 64×64 table: 0.46 ns per pair, streamed over all pairs, which is its best case. Computed from magic attacks: 2.52 ns. The table stays.
- `GenerateLegal`: 103.9 ns per position, averaged over Murphy's 23 perft positions, with 0 allocations. Make + Unmake is unchanged at 17.1 ns per move.

Perft timings on 2026-12-06 (PR 8b, default GOAMD64=v1 build, so not a baseline):
- fast set (32 positions, about 35M leaves): 0.70 s with every interior node checked (copy, hash recompute, `==`), plus 0.30 s unchecked. Medians of 5.
- deep set (6 positions, 1.45 billion leaves): 9.6 s, about 150M leaves/s with bulk counting.
- the oracle perft (allocating pseudo-legal moves plus a make/unmake filter) is the slow one-off cross-check for every count.

Perf candidates. Each becomes its own perf PR after the PR 12 perft speed baseline (PR 9 is ci/deep-perft), backed by NPS figures:
- pawns are generated per pawn, not set-wise by shifts (chosen for one code path through pins);
- slider moves go through a `sliderAttacks` func value, an indirect call per piece that PGO may devirtualize;
- `kingSafety` always runs the pin finder, even with no snipers.

A double-check early return in `generate` changed no behaviour (`checkMask` is 0 in double check), so its mutant survived. It was removed rather than kept untested.

**Why:** the baseline should start from known numbers, with a list of hypotheses rather than guesses.
**How to apply:** after the PR 12 baseline, profile perft before touching any of these, and keep a change only with a perft-speed gain at the same node counts. See [[make-unmake-cost]].

Informal trial of the perft baseline script (2026-12-07, commit 89f1498, Ryzen 7 5800X, Windows, Balanced plan, busy machine; NOT the baseline):
- Kiwipete d5, every leaf made: about 30 Mnps.
- Kiwipete d5, bulk counting: about 206–210 Mnps.
- Start position d6, every leaf made: about 31 Mnps.
- Start position d6, bulk counting: about 139–141 Mnps.

Bulk runs take about 0.9 s and pick up one outlier run in five (2–4% spread). Leaves runs (4–6 s) stayed at 0.3–1.2%. Kiwipete bulk beats the start position because more moves per node amortise generation.

Perf candidate for after the baseline: `var list MoveList` zeroes about 1 KB per interior node in Perft and PerftMakeLeaves. Go cannot skip that zeroing, so the fix is a per-ply stack of lists kept by the caller (the search will want one anyway).
