---
name: opening-book-facts
description: official-stockfish/books facts for the SPRT book switch - UHO_Lichess_4852_v1 and 8moves_v3 hashes, sizes, format; fastchess book loading and DrawRatio pitfalls (read 2026-12-09)
metadata:
  type: reference
---

Read on 2026-12-09 at books commit 37751b08 (still the repo head, dated 2026-11-14; CC0-1.0):
- **UHO_Lichess_4852_v1.epd.zip**: 42,877,788 bytes, zip SHA-256 `4e298f11e8acfa106babe02968f2e61582145e7874c59284690b20b9650e0e07`. It unzips to one file, 174,889,110 bytes, SHA-256 `7a7f6470615a69c6cf23d565417701d38732876f480af90d67b42abade35644a`. It has 2,632,036 lines, each a full six-field FEN, with LF line endings and no opcodes: 1,457,270 have White to move and 1,174,766 Black. The lines are 2 to 16 plies deep.
- **8moves_v3.pgn.zip**: zip SHA-256 `7e1e9dd1...` (pinned in fetch-book.sh). The unzipped 8moves_v3.pgn is 8,037,438 bytes, SHA-256 `5835239f88cc2c7511b177c32392a69f3ede21819cf0616f80a7f907cd21d17e`.
- The repository holds no UHO_2024 files. Those come only from Pohl's site, sp-cc.de, as uho_2024.7z, which states no licence beyond "(C) 2024 Stefan Pohl".
- In fishtest, `server/fishtest/util.py` says: "Assume all tests use default book (UHO_Lichess_4852_v1)".

fastchess 1.8.3, read from its source:
- `file=` sets the book format from a `.epd` or `.pgn` suffix, and a later `format=` key overrides it.
- With an unknown suffix and no `format=`, it only prints a warning and **plays every game from the start position**. Refuse unknown suffixes at our boundary.
- The EPD reader loads the whole file. For `order=random`, it shuffles it with the `-srand` seed and then truncates it to `-rounds` openings. Both readers throw "No openings found" when they read nothing.
- With `penta=true`, `DrawRatio` is the share of 1–1 pairs (WL + DD). It is **not** the share of drawn games: that is Draws / Games from the `Games:` line.

**How to apply:** use these figures for the book-table PR and in any discussion of the draw-rate trigger. See [[fastchess-local]].
