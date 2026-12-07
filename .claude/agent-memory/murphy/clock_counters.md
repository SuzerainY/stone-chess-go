---
name: clock-counters
description: My judgment on halfmove/fullmove overflow (saturate at 65535) and the Phase 2 draw-check ordering it relies on
metadata:
  type: project
---

Advised 2026-12-06 (PR 10 fuzz find): saturating both uint16 clocks at 65535 is chess-correct; no lower clamp.

**Why:** halfmove >= 100 is already "50-move reached", so any value 100..65535 means the same thing; wrapping to 0
was the real bug (un-draws a drawn position, zeroes the repetition-scan bound). Fullmove has no chess meaning to
search. Lower clamps change FEN round-trip output for no chess gain.

**How to apply:** in Phase 2 review, check (a) the 50-move test runs before the repetition scan, so the scan never
looks back more than 99 plies and needs no key-ring-capacity guard from the clock; (b) the mate-at-100 exception;
(c) the root never returns a draw score without a bestmove; (d) time management does not use fullmove (FEN-started
games make it meaningless). Related: [[ep-hashing-rule]], [[uci-input-facts]].
