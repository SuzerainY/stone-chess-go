---
name: nnue-data
description: Facts for the Phase 5 data tool and first net - bullet's formats, measured label rates and depths, other Go engines' approach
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

- A result weight for each position is possible: `wdl_adjust_function` on the trainer's builder gets the position, and `ChessBoard` has 3 public spare bytes to mark its source (read at d8a6bee, 2026-12-16).

**Lichess games** are out of the training data, even as starting positions (owner, 2026-12-16).

**Bootstrapping elsewhere:** published engines started from material-only or random evaluations and still got there, and relabelling the same data with a newer net gained one engine 24-50 Elo each time. So the first labeller sets how long it takes, not how strong the net ends up.

**Other Go engines:** Zahak and Counter both use float32 nets with assembly kernels and a Go fallback. An int16 accumulator gets twice their lanes per vector.

**Measured on df38399, 2026-12-16** (16 threads, one process, self-play from 8 random plies, soft node limits; measure again with the tuned HCE)
- 5,000 nodes: 7,650 used on average, median depth 6, about 5,250 labels/s. 20,000: 30,540 used, depth 8, about 1,350/s. Average nodes to depth 6, 8, 10: 9,000, 31,600, 103,500; about four times more in openings than in endgames.
- 16 workers give 20-25% more than 8. A table of 1 to 16 MB makes no clear difference.
- A cleared table and history make labels identical for any number of workers, and a longer search passes through the shorter limit's result exactly (4,000 of 4,000).
- Spacing sets the cost, not the filters: 76 positions of a 138-ply game pass, 40 fit 2 plies apart, 21 fit 4 plies apart.
- **Trap:** workers must copy the `board.Position` they search. Two searches sharing one made a search run for ever.
- `go build -overlay` adds a throwaway main and changed engine files without touching the repository.
