---
name: make-edge-positions
description: Make/unmake edge positions I derived for PR 7 review (2026-12-06), results confirmed by Stockfish 19, plus Phase 2 repetition and book-key concerns
metadata:
  type: project
---

All 26 `makeCases` of PR 7 matched Stockfish `d` output exactly. Stockfish also uses the legal-only ep rule, so our FENs line up with Stockfish tools.

Extra positions I proposed, with results confirmed by Stockfish:
- Two capturers, and the first one tried (d4, the LSB) is pinned: `8/8/5B2/8/3p1p2/2k5/4P3/7K w - - 0 1`, e2e4 gives `8/8/5B2/8/3pPp2/2k5/8/7K b - e3 0 1`.
- A double push that discovers check, so no ep capture helps: `8/8/8/8/3p4/8/R3P2k/4K3 w - - 0 1`, e2e4 gives `8/8/8/8/3pP3/8/R6k/4K3 b - - 0 1`.
- A double push that gives check, and ep removes the checker: `8/8/8/4k3/2p5/8/3P4/4K3 w - - 0 1`, d2d4 gives `8/8/8/4k3/2pP4/8/8/4K3 b - d3 0 1`.
- A rook goes off its corner and comes back: from `r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1`, a1a2 a8a7 a2a1 a7a8 gives `... w Kk - 4 3`. The pieces stand as at the start, but the rights differ, so this is not a repetition (FIDE 9.2).

Phase 2 concerns I raised:
- The key ring holds 256 entries. 100 (the halfmove limit) plus the maximum search ply must stay at or below 256. The repetition scan must also be bounded by the plies actually pushed since the FEN was loaded.
- Null moves must stop the repetition scan.
- A Polyglot book key must not reuse `p.ep`. Polyglot adds the ep file whenever an enemy pawn stands next to the pushed pawn, whether or not the capture is legal.

**Why:** these cases test the make path (ep after a push, rights set by the mask), which FEN tests reach only indirectly.
**How to apply:** use them when a Phase 2 repetition or TT bug appears near double pushes or castling.
