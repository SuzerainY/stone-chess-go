---
name: rated-day1-check
description: First rated-day check (2026-12-08, 79 rated bot games, v0.1.0) - lag numbers, a concurrency breach from a lichess-bot POST retry, repeat-opponent rate, Black opening hole (4...Qe4+ line), wrong-bishop endgame, settled blitz rating, EPD candidates
metadata:
  type: project
---

Checked 2026-12-08 with the lichess-bot DEBUG logs (lichess_bot_auto_logs/, which have engine `info` lines; the
top-level lichess-bot.log is INFO only and hides Tracebacks) and Stockfish at 150k nodes/ply on all 84 bot games,
5M nodes multipv 2 on flagged moves. Log times are UTC-6 (CST), not UTC-5. The PGN dir held 103 games; the
brief's table missed MhySBiWz (rated rapid loss), so rated was 79 games: +46 =5 -28.

**Bug scan: clean.** 0 time losses, 0 `bestmove 0000`, 0 hard-limit overruns (go-to-bestmove minus hard limit:
max +10 ms, which is log/pipe overhead), 0 depth collapses once mate-score and single-legal-move exits are
excluded (228 raw hits were all those exits). Lag on 5012 clocked moves (clock drop + inc - go-to-bestmove time):
median 148, p90 377, p99 414, p99.9 649, max 1082 ms (fmkmnJpn ply 3, early). Same bimodal mix as day 0. I kept
Move Overhead 300: lowering it buys <=2% think time at 3+2 and fails the 90-move 0-inc test.

**Not a Stone bug, but real:** a challenge POST hit lichess-bot's 2 s read timeout, backoff re-sent it, and both
challenges were accepted: 4dFKxVcA and lnoSxawS ran at the same time vs the same bot ("Process Used. Count: 2").
Concurrency 1 is not guaranteed by lichess-bot a31b965.

**Repeats:** 11/79 rated games (13.9%) were a same-colour repeat; 21 any colour. That matches chance when matchmaking
draws ~64 games from a pool of ~90 bots, not a fault. True replays: xZnl82Xx = FGphsx1O (all 73 plies),
AFsPPO2y/vJhaq68K (74 plies shared at different time controls), kfRGChxU/JFt1D8bG (69). 3/79 = 3.8%.

**Patterns (>=3 games, different opponents, batch of 79):**
- Black openings: Stockfish at move 12 averages -68 cp for Stone as Black vs +147 as White; 21/38 Black games at
  -70 or worse, 14 at -150. Line 1.e4 Nc6 2.d4 d5 3.exd5 Qxd5 4.Nf3 Qe4+? 5.Be2 Nb4 6.Na3 lost 3 of 3 (4AduRuHN,
  ios3RyxX, MhySBiWz): `r1b1kbnr/ppp1pppp/2n5/3q4/3P4/5N2/PPP2PPP/RNBQKB1R b KQkq - 1 4` Qe4+ -250 vs e5 -24 (5M).
  Stone still scored 24/38 as Black, so it is a hole for stronger bots and book bots, not today's main loss cause.
- Endgame knowledge: 4dgMgvZb (KB+gh pawns v KN+P, 10+2) TB-won 5 times and thrown 5 times (51.Bc6, 56.Bc2,
  58.h6, 76.Bxe4, 80.Kf4), then 83.Ke6 allowed Nxh7 gxh7 = wrong-bishop rook pawn; Stone eval +4.2 to +5.7
  throughout. ph4ENVM3 38.Be3 threw +6.6 -> +0.3, drawn. kfRGChxU KBB v KN was a cursed win (TB), correct draw.

**Strength (estimates):** blitz settled ~1870 (not provisional, flat 1847-1887 over the last 30); rapid ~1964
provisional, still falling. Perf: blitz 1873 +-90, rapid 1980 +-146. My CCRL Blitz guess 1700-2000; human
Lichess blitz 1950-2250, unchanged (no new human games). Gauntlet will settle it: record the miss here.

**Why:** baseline for the next session's bug scan and the first batch review. **How to apply:** reuse the lag
method and thresholds; compare the Black-opening numbers after any book or search change; watch for another
"Count: 2". Related: [[lichess-golive-review]], [[time-management-judgments]], [[conversion-and-gauntlet]].
