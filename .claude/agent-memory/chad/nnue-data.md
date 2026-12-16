---
name: nnue-data
description: Facts for the Phase 5 data tool and first net - bullet's formats, Lichess dumps, other Go engines' approach
metadata:
  type: reference
---

The roadmap (P4, P8, Phase 5) has the decisions. These are the facts behind the file formats; read in December 2026, so check them again before building.

**bullet** (MIT, no releases; pin a commit)
- It loads `sfbinpack`, `montybinpack`, `viribinpack` and its own 32-byte `ChessBoard`.
- `ChessBoard`: occupancy as u64, 16 bytes of 4-bit pieces in square order (bit 3 is the colour), score i16, result u8 (0, 1, 2), our king's square, the enemy king's square flipped by 56, 3 spare bytes. It is stored from the side to move: with Black to move, flip the board, swap colours and negate the score and result. It holds no castling rights.
- Its text form is `FEN | score | result`, from White's side, with the result as 1.0, 0.5 or 0.0.
- `viriformat` stores whole games: a 32-byte start board, then 4 bytes a move with the score, ended by 4 zero bytes. bullet's docs recommend it for self-play. An unmoved rook with its right is piece type 6, and castling is king takes rook, so Chess960 starts need no extra field.
- Its simplest example trains (768→128)x2→1 for 40 superbatches of about 100M positions.

**Lichess game dumps**
- Monthly PGN in zstd, about 7 times larger unpacked; about 95M standard games a month.
- Go's standard library has no public zstd, so stream through an external `zstd -dc`. `notation.ParseGames` takes the whole text as a string and can't stream a month.
- Broadcast games are CC BY-SA, not CC0.

**Bootstrapping elsewhere:** published engines started from material-only or random evaluations and still got there, and relabelling the same data with a newer net gained one engine 24-50 Elo each time. So the first labeller sets how long it takes, not how strong the net ends up.

**Other Go engines:** Zahak and Counter both use float32 nets with assembly kernels and a Go fallback. An int16 accumulator gets twice their lanes per vector.

**Before choosing a node budget,** measure nodes to depth and NPS on the finished Phase 4 search. The old figures were from before pruning.
