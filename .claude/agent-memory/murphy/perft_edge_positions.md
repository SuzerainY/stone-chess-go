---
name: perft-edge-positions
description: My two hand-derived perft(1) edge positions (double check + king x-ray, ep evading check), verified by Stockfish 19 on 2026-12-06
metadata:
  type: project
---

Hand-derived for the Phase 1 perft suite and confirmed by Stockfish 19 `go perft` on 2026-12-06:

- Double check + king x-ray: `k7/8/8/8/8/3n4/8/r3K2R w K - 0 1`, perft(1) = 2 (e1e2, e1d2). Kf1 must be illegal because the rook ray continues through the king's old square.
- En passant that answers check: `8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1`, perft(1) = 9. A generator that only allows captures on the checker's square gives 8.

Startpos d5 = 4,865,609, quoted from memory, also matched.

**Why:** these positions have no published counts. They target bugs the standard suites cover only indirectly.
**How to apply:** if Stone fails either one, the generator is wrong, not the count.
