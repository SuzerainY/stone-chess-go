---
name: nnue-data
description: Facts for Phase 5 data and nets - bullet's formats and toolchain, label and relabel costs, why the HCE book failed
metadata:
  type: reference
---

**bullet** (MIT; train/ pins d8a6bee)
- It loads `sfbinpack`, `montybinpack`, `viribinpack` and its own 32-byte `ChessBoard` (side to move, no castling rights).
- A result weight per position is possible: `wdl_adjust_function` gets the position.
- On this toolchain: CUDA 13.3.1 calls CCCL `thrust_13.3` (the 13.5 guide's `cccl_` name makes its installer exit 127 having installed nothing). CUDA 13 DLLs sit in `bin\x64`. A shell older than the install lacks CUDA_PATH: read the machine environment. `DirectSequentialDataLoader` ignores `test_set`, so validation loss needs our own evaluator. (768→256)x2→1 SCReLU: 12.3M pos/s on the 3070 (toy data), so 40 superbatches of 100M take ~6 min.
- AdamW clips to ±1.98 by default; init seed fixed; `bullet-utils shuffle` is clock-seeded; `examples/simple.rs` is the quantised inference, `eval(fen)` the float.

**Label costs**
- 16 workers give 20-25% more than 8 (8 cores, 16 threads).
- Relabel on kept positions (20k soft, 80k cap): 29,475 nodes, depth 8.7; 7 workers 540/s beside the bot, 710 idle; 15: 965.
- **Trap:** workers must copy the `board.Position` they search. Two searches sharing one made a search run for ever.

**The HCE book failed, 2026-12-25** (blind read at most 5 silly lines in 50; final positions at most 5% beyond ±150 by the reference engine)
- Moves scored at 1k, 20k or 50k nodes: 13-16 silly lines in 50 each time, 10-14.6% beyond ±150. Depth changed nothing; nor did a 200k final gate, which cost no extra rejections. The faults (castling given up, bishops sent home, free pawns) sit within 50 cp of best in the HCE itself.
- Sampled candidates (draw, search deeply, accept within the margin): ~0.6 worker-s a line at 20k, 1.2 at 50k.

**Drawn-endings labelling (2026-12-27):** Lichess's tablebase API takes ~1.2 s a query with our 1 s gap. The first-ply set needed 4,959 queries (1 h 40 m) for 800 draws: won types such as KQvK never fill, so they are queried to the end. In that set `v1.0.0` overrated the stronger side by about +100 cp on average, up to +744 (KQvKP).
