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
- v1.0.0 games, 5k soft/20k cap, 15 workers beside the bot: 40 s a 1,000-game chunk, about 159k searches (7.3k nodes each, derived) and 29.4k kept train positions per chunk. Net 1 costs 1.30x the HCE per node (bench 2.99M against 3.90M nps, paired). Games at 20k soft cost about 4x those at 5k (2026-12-28).
- Relabel on kept positions (20k soft, 80k cap): 29,475 nodes, depth 8.7; 7 workers 540/s beside the bot, 710 idle; 15: 965.
- **Trap:** workers must copy the `board.Position` they search. Two searches sharing one made a search run for ever.

**The HCE book failed (2026-12-25):** its faults sat within 50 cp of best in the HCE itself, so no search depth (1k to 200k nodes) cut the silly lines below 13 in 50.

**Drawn-endings labelling (2026-12-27):** Lichess's tablebase API takes ~1.2 s a query with our 1 s gap. The first-ply set needed 4,959 queries (1 h 40 m) for 800 draws: won types such as KQvK never fill, so they are queried to the end. In that set `v1.0.0` overrated the stronger side by about +100 cp on average, up to +744 (KQvKP).
- selfplay randomPlies checked for an ending only after its last ply (fixed by fix/random-plies-ending); the 2026-12-25 run has 2 such branches, stripped in games-stripped/. Sample checks miss rare reader faults: read every chunk once.
- bullet on the 3070: raw.bin floats differ run to run with the same binary (about 1/3 of them, by at most 1.3e-6). The one-superbatch quantised.bin still repeated bit for bit across 5 runs and two builds (2026-12-28). Compare quantised nets, not raw.bin, and don't expect a 40-pass run to repeat exactly.
- stone-train builds are not byte-reproducible: the same train/ source built in two worktrees gives different hashes. Name a net's trainer by the hash recorded in its run folder, not by a rebuild.
- Replaying a whole self-play run is cheap: the 2026-12-25 run's 3700 chunks (4.1 M games) parse and replay in 474 s on 2 cores. A one-off reader built in a `git archive` copy (internal packages need the module) beats sampling; local Syzygy via python-chess beats the Lichess API.
