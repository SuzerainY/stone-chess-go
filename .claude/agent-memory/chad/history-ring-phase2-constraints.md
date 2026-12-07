---
name: history-ring-phase2-constraints
description: Murphy's constraints on the 256-key history ring and repetition detection, to honour when movegen, search or the opening book touch history
metadata:
  type: project
---

Murphy's Phase 2 notes, passed on by Angela on 2026-12-06 after PR 7. They are also in Murphy's own memory.
- The 256-key ring must cover 100 plies plus the maximum search ply. Add a test once a max-ply constant exists.
- The repetition scan stops at min(halfmove clock, plies pushed), and also at a null move.
- A Polyglot book key must be computed on its own. It must not derive from `p.ep`, because our en passant square is set only when a legal capture exists, which differs from Polyglot's rule.

**Why:** the ring is storage only in PR 7. These limits decide whether repetition detection is correct once search and the book arrive.
**How to apply:** check this list whenever a design touches history, null moves or book probing, starting with PR 8 and Phase 2. See [[make-unmake-cost]].

More from Murphy (2026-12-06, PR 10 clock fix). The clocks now saturate at 65535, so any halfmove of 100 or more means the 50-move rule is reached.
- Run the 50-move check before the repetition scan. The scan then never looks back more than 99 plies.
- At the root, always return a legal bestmove, even when the position is already drawn.
- Time management must not use the fullmove number (FEN bookkeeping only). Use material instead.

Plies count, built in Phase 2 PR 2 (feat/position-queries, 2026-12-06): `keyRing.plies` is a uint64 count of pushes less pops, and `uint8(plies)` is the head. It costs nothing: make/unmake 18.20 to 18.15 ns, keyRing still 2056 B, no bounds check. The repetition scan bound is min(halfmove, history.plies). Avoid a separate counter or an Undo field for this.
IsDraw cost (PR 3, 2026-12-06, v3, medians): 5.6 ns typical (10 reversible plies), 29 ns longest scan (99 plies), 55 ns mate-at-100 path (stack MoveList, no heap). Returning from the 50-move branch keeps the scan below 100 plies, so it never wraps the ring.
