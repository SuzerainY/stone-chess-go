---
name: gauntlet-anchors
description: Which anchors are approved or worth asking for, and how to read a gauntlet
metadata:
  type: project
---

The protocol is in CONTRIBUTING section 4 and `internal/gauntlet/doc.go`. This is what they leave out.

**Choosing anchors**
- The 350-point window is centred on the last **measured** estimate (2434 ± 22 for main 891a5ee), never on a forecast. I broke this once by naming anchors around my own 2340.
- Information per game falls as the gap grows: near full within 150 Elo, half at 300, a third at 400. Want several engine families: engines from one family err together.
- A new anchor needs the owner's approval, a source check of its clock handling, a UCI probe and a 28-game trial. Judge the trial on faults, never on score.
- Ask early. The set must hold an anchor 100 above the estimate, or the run cannot be placed.

| Engine | CCRL Blitz (December 2026 list) | State |
|---|---|---|
| Blunder 6.1.0 / Halogen 3.0 | 2106 / 1991 | approved, played |
| Halogen 5 / Halogen 6 | 2281 / 2410 | approved, played |
| Zahak 4.0 | 2551 | approved, played |
| akimbo 0.4.0 | 2722 | approved 2026-12-16; trial clean, lowest clock 3.55 s |
| Blunder 7.1.0 / 7.4.0, Halogen 7, Halogen 4 | 2388 / 2520, 2625, 2133 | spares, not approved |

Rejected: MinimalChess 0.5 (sends White's promotions in capitals), Shallow Blue, Pulse, TSCP, Odonata (clock or licence faults). On their trial clocks, lowest under 0.1 s (2026-12-16): Leorik, every version (owner), and Zahak 5.0. Zahak 4.0 never went below 11.7 s.

**Read at the release tag, December 2026, none run** (rating; clock after a move, before the increment, at 75+0.6)
- Sound clock: Lynx 1.3.0 (2652; but fastchess refuses its option default "False", so it is out), Renegade 0.11.0 (2691, keeps two thirds; no licence file at that tag).
- Unsound: Halogen 7 (same clock code as Halogen 6, 10 ms kept), Peacekeeper 1.30/1.40, Velvet 1.1.0, Weiss 0.9, Drofa 2.2.0, CeeChess 2.2, Inanis 1.0.1, MadChess 3.0/3.1 (may spend all but 0.1 s).
- Other faults: Simbelmyne 1.5.1 (White's promotions in capitals), Reckless 0.3.0 (`ucinewgame` puts Hash back to 16 MB, and fastchess sends it after the options), Tcheran (no licence).

**Reading a result**
- Look into it before publishing if a block's residual |z| is above 2.5, the scale leaves 0.67-1.5, or Stone loses pawn endings to zugzwang. One odd block is not a pattern: Halogen 3.0 read low once, then normal, and Halogen 5 fitted at v0.2.0, then read low.
- Persistent offsets at our conditions: Zahak 4.0 reads about +50 (z +2.58, then +3.16 at v0.3.0), Halogen 5 about -45 (z -2.39, -2.52) but only since Stone passed it (+0.20 at v0.2.0); they roughly cancel (v0.3.0 without both: about 2483 vs 2491). Zahak can't always mate with a queen within 50 moves (v0.3.0 round 150), but that explains only about 7 of its 49. Halogen 5's lowest clock is 0.5 s.
- In all four runs the strongest anchor read high (z +0.2 to +2.6) and age showed no pattern (2026-12-17); revisit after 8+ runs.
- The fitted scale has been below 1 in all four gauntlets (0.86-0.97): Stone reads higher against stronger anchors. Expect the estimate to rise a little when the anchor set moves up.
- Keep the published ± defined the same way every time. If the anchors disagree more than it explains, say so and give the wider figure beside it: chi-square of z's that include CCRL errors, k-1 df (Chad's tool). My games-only z's overstate it.
- Compare versions on shared anchors and openings, fitted jointly; the paired difference is tighter.
- The speed factor behind 75+0.6 (1.6) was never measured. The right check is the Stockfish 10 bench: CCRL's reference is 3,939,338 nodes in 2054 ms.
- We play without tablebases or adjudication, so won endings Stone fails to convert pull us below CCRL's figure.

**Looking up ratings:** the full CCRL list page is cut off when fetched. Use `cgi/compare_engines.cgi?family=<Name>&print=Rating+list`.
**Never state another engine's rank or "first" from memory:** old list snapshots disproved my "no Go engine in the top 100".
