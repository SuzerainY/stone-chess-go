---
name: draw-test-positions
description: Phase 2 PR 3 draw-detection rows (insufficient material, 50-move, repetition, order), SF-key verified 2026-12-06, plus my root-repetition convention call
metadata:
  type: project
---

Rows are {name, fen, moves, ply, want}; ply = how many final moves are inside the search tree. Every row was
checked 2026-12-06: Stone accepts FEN+moves, Stockfish 19 `d` keys give the repetition counts, `go perft 1` gives
mate/stalemate, and all rows passed against Chad's IsDraw (feat/draw-detection, 23bbd47) in a scratch copy.
SF rejects halfmove 65535 ("Rule50 counter out of range"), so F11 was checked only on our side.
S = start FEN, C = `r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1`, SH = `g1f3 g8f6 f3g1 f6g8`.

Insufficient material (ply 1):
- I8 `k4b2/8/3b4/6B1/8/4B3/8/2B4K w - - 0 1` draw (3 dark B v 2 dark B)
- I9 `2b4k/8/4b3/8/8/3B3b/8/K4B2 b - - 0 1` draw (all light)
- X6 `k4b2/8/3b4/6B1/8/4B3/8/2B2B1K w - - 0 1` not (one light B among dark)
- X8 `8/8/8/4k3/8/8/7p/2B1K3 w - - 0 1` not; X10 `3qk3/8/8/8/8/8/8/4K3 w - - 0 1` not
- P0 `8/1P6/8/8/8/5k2/8/2B1K3 w - - 0 1` "" not; P1 same + `b7b8b` draw (b8 dark like c1)
- P2 `8/P7/8/8/8/5k2/8/2B1K3 w - - 0 1` `a7a8b` not (a8 light)
- P3 `1n6/P7/8/8/8/5k2/8/2B1K3 w - - 0 1` `a7b8b` draw; P4 `n7/1P6/8/8/8/5k2/8/2B1K3 w - - 0 1` `b7a8b` not
- P5 `8/P7/8/8/8/5k2/8/4K3 w - - 0 1` `a7a8n` draw; P6 same `a7a8q` not
- P7 `4k3/8/8/8/8/8/p7/2B1K3 b - - 0 1` `a2a1b` draw; P8 `8/8/8/4k3/8/8/3p4/2B1K3 w - - 0 1` `e1d2` draw
Fifty-move (base B50 = `8/8/8/4k3/8/8/7P/R3K3 w - - 99 80`):
- F2 B50 `h2h4` ply1 not; F4 `8/8/8/4k3/8/8/7P/4K2R w K - 99 80` `e1g1` ply1 draw (castling does not reset)
- F7 `7k/5K2/8/8/8/8/8/6Q1 w - - 99 80` `g1g6` ply1 draw (stalemate at 100)
- F8a B50 with clock 98 `a1a2` ply1 not; F8b same `a1a2 e5e4` ply2 draw
- F11 B50 with clock 65535 `a1a2` ply1 draw (saturation keeps it drawn)
- F5 `6k1/5ppp/8/8/8/8/8/R5K1 w - - 99 80` `a1a8` not (mate); F6 `6k1/5pp1/...` same move draw (Kh7)
Repetition (ply 1 unless noted):
- R3 S `g1f3 g8f6 b1c3 b8c6 c3b1 c6b8` ply6 draw (twofold in tree, not the root)
- R5a S `SH g1f3` not
- R7a C `a1b1 a8b8 b1a1 b8a8` x2 not (Kk position only 2x; placement 3x); R7b x3 draw
- R8b `4k3/8/8/8/3pP3/8/8/4K3 b - e3 0 1` `e8d8 e1d1 d8e8 d1e1` x2 not (setup has legal ep); R8c x3 draw
- R9a `8/8/8/8/k2pP2R/8/8/4K3 b - e3 0 1` `a4a5 e1d1 a5a4 d1e1` x2 draw (ep pinned, dropped, setup counts;
  earliest match at distance 8 = plies played)
- R9b `8/8/8/8/k2p3R/8/4P3/4K3 w - - 0 1` `e2e4` + `a4a5 e1d1 a5a4 d1e1` x2 draw (match at distance 8 =
  halfmove: inclusive bound after a reset)
- R11 S `SH`x63 `e2e4 e7e5` `SH`x2 draw (262 plies, ring wrap through Make); R11b with `SH`x1 not
- R12 `8/8/8/4k3/8/8/8/R3K3 w - - 0 1` `e1d1 e5d5 d1e2 d5e5 e2e1 e5d5 e1d1 d5e5 d1e1` not (triangulation:
  same placement other side to move)

Root convention, my call 2026-12-06: a single in-tree return to the ROOT position is not a draw (SF/Ethereal:
earlier occurrence must be strictly after the root). Reason: every draw it reports stays true as the game goes on
(history only grows), so Phase 4 TT entries never hold a 0 that expires when the root moves; the cost is at most one
wasted shuffle cycle when winning, and perpetuals are still seen (one ply later).

**Why:** a lasting position set for any later draw/repetition regression, and a convention to re-check in Phase 4.
**How to apply:** reuse these when a draw bug appears; if Phase 4 shows winning positions shuffled back to the root
in self-play logs, revisit the convention. Related: [[clock-counters]], [[ep-hashing-rule]], [[make-edge-positions]].
