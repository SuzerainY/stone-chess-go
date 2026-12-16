---
name: gauntlet-anchors
description: Which anchors are approved or worth asking for, the fixed forecast for main 891a5ee, and how to read a gauntlet
metadata:
  type: project
---

The protocol is in CONTRIBUTING section 4 and `internal/gauntlet/doc.go`. This is what they leave out.

**Choosing anchors**
- The 350-point window is centred on the last **measured** estimate (2146 ± 23 until the next run), never on a forecast. I broke this once by naming anchors around my own 2340.
- Information per game falls as the gap grows: near full within 150 Elo, half at 300, a third at 400. Want several engine families: engines from one family err together.
- A new anchor needs the owner's approval, a source check of its clock handling, a UCI probe and a 28-game trial. Judge the trial on faults, never on score.
- Ask early. The set must hold an anchor 100 above the estimate, or the run cannot be placed.

| Engine | CCRL Blitz (December 2026 list) | State |
|---|---|---|
| Blunder 6.1.0 / Halogen 3.0 | 2106 / 1991 | approved, played |
| Halogen 5 / Halogen 6 | 2281 / 2410 | approved, played |
| Zahak 4.0 / Leorik 2.1 | 2551 / 2567 | approved, first use is the run below |
| Zahak 5.0 | 2726 | approved; needed once the estimate passes about 2450 |
| Blunder 7.1.0 / 7.4.0, Halogen 7, Halogen 4 | 2388 / 2520, 2625, 2133 | spares, not approved |

Rejected: MinimalChess 0.5 (sends White's promotions in capitals), Shallow Blue, Pulse, TSCP, Odonata (clock or licence faults).

**The run on main 891a5ee, routine size, fixed before it started**
- Forecast 2340, 80% band 2285-2395. It is the self-play sum since v0.2.0 shrunk to about 236 Elo, times 0.75-0.9.
- Expected scores: Zahak 4.0 24% (or Leorik 23%), Halogen 6 41%, Halogen 5 58%, Blunder 6.1.0 78%, Halogen 3.0 87%.
- Zahak 4.0 leads if its trial is clean, with Leorik 2.1 as its substitute. If the first block is invalid through the anchor's faults, play the other four and add the substitute's block later, after the identity check. The fifth block is played whatever the four show. If the substitute fails on faults too, the four stand. A Stone fault stops the run.

**Reading a result**
- Look into it before publishing if a block's residual |z| is above 2.5, the scale leaves 0.67-1.5, or Stone loses pawn endings to zugzwang. Halogen 3.0 has read low once (z -2.1), then normal.
- Compare versions on the anchors and openings they share. The paired difference is tighter than the two estimates.
- The speed factor behind 75+0.6 (1.6) was never measured. The right check is the Stockfish 10 bench: CCRL's reference is 3,939,338 nodes in 2054 ms.
- We play without tablebases or adjudication, so won endings Stone fails to convert pull us below CCRL's figure.

**Looking up ratings:** the full CCRL list page is cut off when fetched. Use `cgi/compare_engines.cgi?family=<Name>&print=Rating+list`.
**Never state another engine's rank or "first" from memory.** I endorsed "no Go engine has been in the top 100", and old list snapshots disproved it.
