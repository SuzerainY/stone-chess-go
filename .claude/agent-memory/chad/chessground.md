---
name: chessground
description: Chessground 10.5.0 behaviour the site's board depends on - callback timing, premove rules, what clears a premove (read from its source 2026-12-18)
metadata:
  type: reference
---

Read from `node_modules/@lichess-org/chessground/src` (board.ts, drag.ts, draw.ts, api.ts) on 2026-12-18.

- Every user callback (`movable.events.after`, `premovable.events.set/unset`) runs through `setTimeout(..., 1)`: never synchronous. A closure read in the callback can be one render stale, so the controller must re-check legality.
- A premove can be set only while `movable.color` is the visitor's colour and `turnColor` is the other side. Passing `movable.color: undefined` on Stone's turn disables premoves.
- `playPremove()` is never automatic. It plays only if `canMove`, which checks `movable.dests` alone, so set the new dests in the same `set()` first. It calls `after` with `{ premove: true }`, then `unset`, in that order.
- `set()` never clears a premove, not even with a new fen: clear it yourself on takeback, new game and game end.
- Built-in clears: mousedown that starts no drag (empty square, enemy piece), drag end, right-click (draw.start calls cancelMove, only while `drawable.enabled`). Escape is not handled.
- Premove geometry is pseudo-legal and offers king-to-rook castling squares; chessops `chessgroundDests` includes both e1g1 and e1h1.

**Testing the board in Playwright (2026-12-18)**
- Read React state from the root's current tree (`__reactContainer$` on `document`, then `stateNode.current`, depth-first to the fiber with `game` and `controller` props). A host node's `__reactFiber$` can be the stale alternate and gave a clock one move old.
- Headless and off-screen Edge under Playwright never report `hidden`, whatever the trick (second page, CDP targets, focus emulation off). Emulate it with a `visibilityState` getter and a `visibilitychange` event.
- /play rejects a FEN chessops calls `isImpossibleCheck` (a pawn-and-knight double check), so the board never appears; filter finder output with it.
- Positions where Stone has exactly one legal move replay deterministically in the browser; build them by enumerating squares around a hand-built core, not by random sampling.
