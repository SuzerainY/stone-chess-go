---
name: quiescence-cost
description: PR 6 measurements — qsearch profile shares, IsDraw in qsearch ~1%, slice param slowed GenerateLegal 2.5%, multi-queen depth-1 node explosion, unpruned oracle limits
metadata:
  type: project
---

- With quiescence, BenchmarkSearch (depth 4, six perft suite positions) went from 11.0 to about 6.2 Mnps; nodes are mostly qsearch nodes. Profile: Evaluate 29% cum (PST sum 23%), GenerateNoisy 21%, Make/Unmake 17%, ordering (fill + next + orderKey) about 10%, InCheck 4%, IsDraw 1.1%.
- IsDraw in quiescence costs about 1%: after a capture the halfmove clock is 0, so the repetition scan reads nothing. Interleaved A/B (7 runs) was within noise and node counts were identical. Kept the full IsDraw at every qsearch node.
- Passing the promotion types to a shared pawn adder as a slice (`[]chess.PieceType`) slowed GenerateLegal from 102.1 to 104.6 ns/position (5 interleaved runs). A separate addNoisyPawnMoves with addQueenPromotions kept it at 102. Hot generator paths should not take slices or extra masks just to share code.
- An unpruned minimax oracle with full quiescence does not finish on kiwipete even at depth 1 (capture trees are exponential without alpha-beta). Oracle tests need small positions (few pieces); six of them at depths 1–3 take about 150 ms.
- Depth 1 on `1q1q1q2/1k6/8/2QqQq2/2qQqQ2/8/1K6/1Q1Q1Q2 w - - 0 1` searches 252,495 nodes (about 40 ms on the 5800X) because qsearch has no pruning in Phase 2. The roadmap's hard limit with 1 s left is 67–135 ms, so depth 1 always completing is a real time risk in multi-queen positions.
- Wall-clock assertions don't belong in `go test`: `make check` runs `go test -race`, which is 5–10x slower. The dev machine has no gcc, so `-race` (cgo) cannot run locally; CI is the only race run.
- Depth 1 always completes and ignores the node limit, so an ordering regression makes node-bound tests slow, not just failing: inverted MVV-LVA searched 1.1 billion nodes (157 s) on Kiwipete depth 1. Run ordering mutants with `-run` on the bound test, or the package hits its timeout before reporting.

**Why:** these numbers decide where qsearch speed comes from (eval, noisy generation, ordering) and why some choices were made.
**How to apply:** before optimising qsearch, profile against these shares; when adding pruning in Phase 4, re-time the multi-queen depth 1. Related: [[eval-cost]], [[movegen-cost]], [[search-testing-pitfalls]].
