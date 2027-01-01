---
name: gauntlet-anchors
description: Which anchors are approved or worth asking for, and how to read a gauntlet
metadata:
  type: project
---

The protocol is in CONTRIBUTING section 4 and `internal/gauntlet/doc.go`. This is what they leave out.

**Choosing anchors**
- The 350-point window is centred on the last **measured** estimate (2434 ± 22 for main 891a5ee), never on a forecast. I broke this twice (2340; v0.4.0 at 2670).
- Information per game falls with the gap: near full within 150 Elo, half at 300, a third at 400. Want several families: one family errs together.
- A new anchor needs the owner's approval, a source check of its clock handling, a UCI probe and a 28-game trial. Judge the trial on faults, never on score.
- Ask early. Need two families 100+ above every likely L, the full-transfer case too (v2.0.0: none above L 3339; I first missed it by letting second versions play freely). Check engines.md first.

| Engine | CCRL Blitz (December 2026 list) | State |
|---|---|---|
| Blunder 6.1.0 / Halogen 3.0 | 2106 / 1991 | approved, played |
| Halogen 5 / Halogen 6 | 2281 / 2410 | approved, played |
| Zahak 4.0 | 2551 | approved, played |
| akimbo 0.4.0 | 2722 | approved 2026-12-16; trial clean, lowest clock 3.55 s |
| Dumb 2.3 | 2833 ± 14 | approved 2026-12-19, played; reads high (top anchor) |

Rejected: MinimalChess 0.5 (promotions in capitals), Shallow Blue, Pulse, TSCP, Odonata (clock or licence faults). On their trial clocks, lowest under 0.1 s (2026-12-16): Leorik, every version (owner), and Zahak 5.0. Zahak 4.0 never went below 11.7 s.

**Clock reads, none run:** sound: Renegade 0.11.0 (no licence), Lynx 1.3.0 (fastchess refuses its option). Unsound: Halogen 7, Peacekeeper, Velvet 1.1.0, Weiss 0.9, Drofa 2.2.0, CeeChess, Inanis, MadChess. Faults: Simbelmyne 1.5.1 (capital promotions), Reckless 0.3.0 (ucinewgame resets Hash).
**v2.0.0 pool (Chad's read, 2026-12-28):** out for clocks near or under 1 s: Drofa 4.1, Zevra 2.7, Monolith 3, Mantissa, Counter 5.5, Belette, Stash 37, Frozenight. Pounce 3.0.0 lost on time by 3 ms. Move Overhead can't rescue an anchor: options stay at defaults. **1 s bar, from source (2026-12-29):** fails if soft holds >~0.7 inc or hard >= c/2 (Polaris, Cadence). Most 3450-3560 engines do; Texel keeps 1 s by design.

**Reading a result**
- Look into it before publishing if a block's residual |z| is above 2.5, the scale leaves 0.67-1.5, or Stone loses pawn endings to zugzwang. Zugzwang check: Stockfish on each loss's first pawn-only position (v0.4.0: all 26 lost on arrival). One odd block is not a pattern: Halogen 3.0 read low once, then normal, and Halogen 5 fitted at v0.2.0, then read low.
- Offsets at our conditions: Zahak 4.0 read about +50 (z +2.58, +3.16) but only +0.68 at v0.4.0, so it was not fixed; Halogen 5 reads about -45 (z -2.39, -2.52, -1.98) since Stone passed it (+0.20 at v0.2.0). Halogen 5's lowest clock is 0.5 s.
- HCE Stone (five runs): strongest anchor read high, scale 0.86-0.97. Net Stone (v2.0.0) flipped it: s 1.087, Igel and Koivisto read low, equal score vs both (z -0.64, -3.61; ~-1.4 with the 30 offset). Don't assume the estimate rises with stronger anchors.
- Halogen 9 fails KRK without TBs (2 of 400, v2.0.0).
- Keep the published ± defined the same way every time. If the anchors disagree more than it explains, give the wider figure beside it: chi-square of z's with CCRL errors, k-1 df (Chad's tool). Games-only z's overstate it.
- Compare versions on shared anchors, fitted jointly: tighter.
- The 75+0.6 speed factor (1.6) is unmeasured; check with the SF 10 bench (CCRL: 3,939,338 nodes, 2054 ms).
- We play without tablebases or adjudication, so won endings Stone fails to convert pull us below CCRL's figure.

**Ratings:** the full CCRL page is cut off; use `cgi/compare_engines.cgi?family=<Name>&print=Rating+list`.
**Never state another engine's rank, "first" or "not listed" from memory or news:** snapshots disproved "no Go engine in the top 100", and Torch, private but given to testers, is on CCRL (I said it wasn't, 2026-12-21). Check the lists.
