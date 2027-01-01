---
name: stone-weaknesses
description: How Stone loses and throws wins, with causes and the phase that should fix each; read before setting priorities or reviewing games
metadata:
  type: project
---

From Lichess games, stress runs and gauntlets up to v0.2.0. Recheck against the current build before quoting.

- **King safety** is the commonest cause in losses that isn't plain depth: its own king left in the centre with queens on, and pawns pushed in front of its castled king (...g5, ...h5, ...f5). Evaluation work, Phase 5. Score stays near 0 until mate is visible.
- **14 losses to debzero and CassidyChess-Bot (2026-12-21, Stockfish-vetted):** 9 king-related with queens on, 5 queenless. v0.4.0's 4: 1 storm, 3 queenless squeezes. The pushes (h4, ...f5, ...h6) were fine when played; the loss came 8-16 moves later, when Stone allowed the lever or outpost they made (...g5 on h4, Ng6). Eval lag 9-29 plies.
- **Trapped pieces, net 1:** WAC.080 (Rd1-a1 traps the a2 queen) missed to 1M nodes at +130; v1.0.0's mobility finds it at 45k. A 768-input net sees no mobility.
- **Passed pawns, both ways.** The Phase 4 term helped, but races are still misjudged by a tempo.
- **Won endings not won:** no progress to move 50, wrong-bishop rook pawns, trades into drawn pawn endings. Depth doesn't cure the last two. CCRL's TB adjudication hides it. v2.0.0 net: wrong bishop +5.5 to +8.7. KQKR (bot 2027-01-01, 180+2): flat +3.78 for 50 moves at 20-26 plies.
- **Net 1 (impression):** ~-0.6 vs a big centre where Igel says +1.7 by move 10; sees losses 8-14 moves late.
- **Drawn endings overrated (v1.0.0, 800 TB draws, 2026-12-26):** stronger side +107 mean up to 5 men, +79 at 6-7; KQvKP +744, KRvKP +332, KPvK +173, KRPvKR +120, yet KRPvKRP ~0. It trades into these. Lesson: sign by the stronger side (side-to-move sign hid +744 as -122), and sample a random ply in the ending, not the trade-in ply. Net 1 (2026-12-27): 93-95 vs 110; better on KRvKP and KRPvKR, worse on KPvKP 95 vs 44 and KNvKP 84 vs 43.
- **Locked structures:** bad bishops and trapped pieces go unseen. v1.0.0 with the e5 chain and no kingside attack shuffles at +0.4 while ...c4, b5-b4, a-pawn roll (Wahoo pair; 30 pairs, no stat effect, 2026-12-24). Net's job, not HCE.
- **Positional squeeze (v0.3.0, U1iyPBrT):** ...f5-f4 and ...g5 gave White e5; Stone then shuffled rooks scoring ~0 while the reference had -2.5 to -4.8 for 8 moves. It saw taking the e5 knight (24...Bxe5) 2 cp from the losing move. Clock and depth were fine.
- **Flat opening eval (v0.3.0, measured 2026-12-18):** per-root sweeps rate 1.e4 e5 2.Nf3 Bd6 equal to Nf6 at depth 6 and 8, 2.Bd3 equal to 2.Nf3, and rim pawn moves (a3, h4, Na3) within 16–20 cp. Depth doesn't fix it; eval does. My claim that a 10 cp window at depth 8 gives sound first moves was wrong: the 2026-12-20 sweep (Stockfish 1M) admitted 1.f4 (loss 53), 1.e4 d5 (50), 1.d4 c5 (41). The bias is systematic, so narrower windows can't fix it; only a vetted table or a better eval can. v0.4.0 at 1M nodes still puts 1.d4 e5 (loss 120) and 1.g4 Nc6/d6/e6 (67-78) in its top 5.
- **Determinism:** games recur, so a win can be replayed; book in Phase 7. Low-node levels: [[play-levels]].

**Conversion tests**
- Self-play mixes attack and defence. Give each build the winning side against the same defender, and play more than 10 games: near-deterministic engines replay one line.
- A 7-man ending whose next zeroing move is 15 or more plies away tests depth, not evaluation.
- KRK in 16 moves and KQK in 10 are the longest theoretical mates, not a pass mark. The bar is that every game is mated; KRK over 24 or KQK over 15 deserves a look.
- A win is usually lost before the score peaks: at +6.37 the game was already a draw. Start at the last ply the reference calls won, then try the suspected missing rule in a scratch copy at several node budgets; that showed the cause in minutes.

Positions: [[positions-outside-the-suites]]. Reviewing: [[reviewing-games]].
