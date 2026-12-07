---
name: phase2-design-judgments
description: My Phase 2 chess design calls (2026-12-06) to check against results - no PeSTO copy (CPW is CC BY-SA), Elo estimate, random-mover gate does not stress the clock
metadata:
  type: project
---

Calls made for the Phase 2 design brief (2026-12-06), to be checked once results exist:
- PeSTO tables not adopted: the CPW page is CC BY-SA 3.0 and the values come from RofChade (talkchess 2018). Advised
  own formula-built tapered PSTs (24-point phase, N1 B1 R2 Q4) until Texel tuning in Phase 5.
- Estimate for v0.1.0: 1500-1850 CCRL Blitz, low-moderate confidence. If the provisional gauntlet says < 1400, suspect
  a bug (qsearch, ordering, time), not the design.
- The random-mover gate is a smoke test, not a strength bar: games end in ~40 moves so the 3+0 run barely touches
  low-clock paths. Advised self-play at very short no-increment TCs (CONTRIBUTING gate step 4 style) for time losses.
- In-check qsearch must search all evasions (no stand-pat) so mate in N is found at depth 2N-1 without check extension.
- Lichess Move Overhead advised 200 ms at first, reduced only with clock data.
- Roadmap review (docs/phase-2-design): mop-up must push the bare king to the edge, not only bring kings together
  (kings-together alone does not mate KRK). KRK/KQK test needs a stated TC and stronger-side-to-move starts.
- Bench switch then SPRT-for-every-bench-change: workable only if eval values are frozen at the switch and not
  hand-tuned until Phase 5 Texel; until Phase 3 the missing piece is the standard opening book, not the script.

- Chad's review round (2026-12-06), my calls:
  - Depth 1 always completes (fallback move is dead code): accepted. Qsearch at depth 1 is bounded by material, not
    by MaxPly; the only risk is width (no SEE/delta pruning) in multi-queen melees. Asked for a timed depth-1 test.
  - Early exits (one legal move, proven mate) only in time-limited searches. `go infinite` never sends bestmove before
    `stop` (UCI); `go depth N` must reach N or the mate suite's 2N+1 check is never run.
  - Move at once when being mated too: with no pruning the mated score is exact and more search cannot change the
    move; saved clock is what wins if the opponent misses it. Phase 4 pruning makes mate scores inexact: re-check.
  - Qsearch: no capture-underpromotions (agreed with Chad). Underpromotions, capturing or not, order last.
  - KRK/KQK starts: legal + stronger side to move is the whole filter; every such start is a tablebase win (KRK
    DTM <= 16, KQK <= 10). Split colours 50/50, adjudication off.
  - Opening book: official-stockfish/books repo is CC0-1.0 (GitHub API, 2026-12-06). Advised 8moves_v3.pgn for the
    stress test and pre-Phase 3 SPRT, fetched pinned; UHO_Lichess_4852_v1 later when draw rate climbs. Advised
    against a self-generated Stone-filtered book for SPRT (circular, unrealistic).
- Depth-1 timing correction (2026-12-07): I had assumed a 320 ms hard limit at 1 s left; Chad showed 60-120 ms with
  0 increment (I left out the 3*soft term). My call: keep "depth 1 always completes" (option 3), no early-stop rule
  and no delta/SEE before Phase 4 SPRT. Measured on Chad's PR 6 (62d3159): depth 1 = 252,495 nodes / 33 ms on the
  10-queen extreme, Kiwipete 1,756, normal 20-900. Without MVV-LVA in qsearch Kiwipete depth 1 was 63M nodes (48 s):
  ordering is the real guard, so I asked for a deterministic node-count test instead of a wall-clock one.
  Re-check if a flag at < 1 s ever shows a long depth 1 in the Lichess logs.

**Why:** these were estimates and judgments, not measurements.
**How to apply:** when Phase 2/3 results arrive, compare and record whether each call held. Related:
[[mate-suite-positions]], [[clock-counters]], [[perft-speed-judgment]].
