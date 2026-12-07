---
name: uci-input-facts
description: How Stockfish and lichess-bot treat position/moves input and go perft, and my PR 10/11 advice (2026-12-06): atomic position, case-folded promo, reject e1h1/0000
metadata:
  type: reference
---

Reference behaviour (from Stockfish source as I know it, not re-verified by running):
- Stockfish `position`: FEN is not validated (garbage can crash it). Moves are applied until the first one that does not match a legal move, then the rest is silently dropped. `to_move` lower-cases the token (old GUIs such as Junior sent `e7e8Q`), and in standard mode only `e1g1` matches castling; `e1h1` and `0000` do not.
- Stockfish `go perft N`: divide lines `move: count`, then a blank line, `Nodes searched: N`, blank line. Its depth 0 behaves like depth 1 (each move counted 1), so never diff against Stockfish at depth 0.
- lichess-bot (python-chess) sends `position startpos moves ...` (or `fen <initial> moves`) with the full list each move, castling as `e1g1` in standard. Each list extends the previous one, so a parse failure almost always hits the newest move: a movegen/notation bug, not corrupt history.

My advice for PR 10/11: all-or-nothing `position` (keep the previous position, report on `info string`), accept upper-case promotion letters, reject `e1h1` and `0000`, replay the whole list through Make every time so the key ring holds real game history.

PR 10 as built (reviewed 2026-12-06) rejects upper-case promotion (`a7a8Q`), against my advice. I accepted that: python-chess `Move.uci()` is always lower-case, and the rejection is loud. Revisit only if a GUI other than lichess-bot is ever targeted.

**Why:** every option on a bad `position` loses that game; what protects Stone is never crashing, being loud, and being easy to test.
**How to apply:** when Phase 2 wires lichess-bot, check what python-chess does with `bestmove 0000` and with a move illegal in its board, then confirm or revise this. See [[make-edge-positions]] for the ring and MaxPly constraint.
