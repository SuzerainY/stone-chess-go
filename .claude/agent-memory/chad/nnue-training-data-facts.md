---
name: nnue-training-data-facts
description: Lichess eval DB format, size and depth distribution; bullet's input formats; Phase 2 nodes per depth and labelling cost; zstd and disk constraints (checked 2026-12-09)
metadata:
  type: reference
---

Checked 2026-12-09 for the Phase 5 data question.

**Lichess eval DB** (`database.lichess.org/lichess_db_eval.jsonl.zst`, updated 2026-12-02):
- 418,731,891 positions; 22,553,228,074 bytes compressed (HTTP Content-Length), about 54 B/position. Sampled zstd ratio 5.1–5.9x, so about 115–130 GB uncompressed. The file is many zstd frames, so a byte-range sample decodes from the next frame magic `28 B5 2F FD` (Python 3.14 has `compression.zstd`).
- Per line: `fen` (no clocks), `evals[]`, each with `knodes`, `depth`, `pvs[]` of `cp` or `mate` plus `line` (UCI). Depth and knodes are per eval. No engine name or version per record: "various flavours of Stockfish within user browsers". No game result, so no WDL.
- lila-ws `EvalCacheApi.isStorableDepth`: depth < 20 is not stored; 20–29 is stored; 30–49 only even depths; 50+ only multiples of 5. Submitters need enough trust (account age, patron, title, games); marked accounts get -9999. Older entries in the file go down to depth 13.
- Sample of about 300k lines at file offsets 0, 25, 50 and 90%: median deepest depth 23–32; depth < 25 for 27–59%; median knodes 7–27M nodes; 11–19% mate scores; 31–47% multi-PV. The file order is not random: the distributions differ by offset.
- Licence: the page says "Database exports are released under the Creative Commons CC0 license." Broadcast games are CC BY-SA 4.0, the one exception. Standard games: 95,146,393 games in Nov 2026 (30.9 GB .zst, about 7.1x uncompressed), 8,410,854,903 in total. About 6% carry a `[%eval]` with no depth.

**bullet** (jw1912/bullet main d8a6bee, 2026-11-27, no tags or releases; MIT):
- Loaders: sfbinpack, montybinpack, viribinpack and DirectSequential (bulletformat `ChessBoard`). bullet pins the crates bulletformat 1.8.0 (last published 2025-02-03) and viriformat 2.0.1 (the crate is at 3.0.0).
- `ChessBoard` is 32 bytes, repr(C): occ u64, pcs [u8;16] (nibbles in LSB order, colour bit 3), score i16, result u8 (0/1/2), ksq u8, opp_ksq u8 (^56), extra [u8;3]. It is stored relative to the side to move: with Black to move the board is flipped (sq^56), the colours are swapped, and the score and result are negated. The text form for `bullet-utils convert` is `FEN | score | result`, White-relative, with the result 1.0/0.5/0.0. `bullet-utils shuffle` spills to temp files when the input is larger than its memory limit.
- viriformat: a marlinformat 32-byte PackedBoard per game, then 4-byte (u16 move, i16 White-relative score) pairs, ended by 4 zero bytes. The docs recommend it for self-play. Castling (README, read 2026-12-09): a rook that still has its right gets piece type 6 ("unmoved rook") in the header, and a castling move is king-takes-rook with move type 2, "to support Chess960", so a DFRC start needs no extra field. bulletformat `ChessBoard` carries no castling at all; the 768 inputs never see it.

**Stone as a labeller** (Phase 2 search, v0.1.0 release binary, SPRT running alongside): bench reads 5.5–7.1 Mnps. Cumulative nodes: Ruy Lopez d6 1.9M, d7 > 10M; Kiwipete d6 1.4M, d7 8.0M. 14 workers at about 50 Mnps give d6 about 100k positions/h and d7 about 18k/h, so labelling has to wait for Phase 4 pruning.

**Constraints:** the Go stdlib has no public zstd (internal/zstd is not importable), so stream with an external `zstd -dc`; zstd is not installed. `notation.ParseGames` takes the whole text as a string and cannot stream a monthly dump. Free space: C: 77 GB, D: 3.3 TB; RAM 32 GB.

**Bootstrapping, as published** (read 2026-12-09): Akimbo README: data "self-generated, starting from material values when akimbo still had an HCE". Stormphrax README: "trained from zero knowledge starting with random weights". Viridithas notes/networkhistory.txt: viri0 (old-version games) weaker than the HCE, viri1 same data shuffled "crushes HCE"; reanalysing the same data with the newest net gave +50 (viri12), +25 (viri14), +24 (viri18). None states positions or generation counts. bullet examples/simple.rs: (768→128)x2→1, batch 16384 × 6104 per superbatch (≈100M), 40 superbatches, wdl 0.75, lr 0.001 step ×0.1 at 18. So the first labeller sets time to strength, not the ceiling.

**How to apply:** start the Phase 5 datagen design from these facts. Re-measure nodes per depth and NPS on the Phase 4 search before choosing a node budget. See [[quiescence-cost]], [[eval-cost]].
