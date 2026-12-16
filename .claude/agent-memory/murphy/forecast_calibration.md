---
name: forecast-calibration
description: Murphy's forecasts against results, the pattern in the misses, and the forecasts still open
metadata:
  type: feedback
---

Correct my first guess by this record before giving any Elo range, and add a line when a result arrives.

| Forecast (self-play unless noted) | Result | Miss |
|---|---|---|
| Table +100-200 Elo STC | +204 ± 47, stopped early; true about 150-250 | slightly low |
| Passed-pawn term +30-70 nElo | +26 ± 17, stopped early; true about 12-25 | 2-3x high |
| Killers and history +46-73 Elo | +118, stopped early; true about 75-110 | low |
| Null move +60-110 Elo against engines | +134 ± 40, paired gauntlet | low |
| SEE in quiescence +60-115 nElo | +23 ± 15; true about 10-15 | 4-5x high |
| PVS +15-50 nElo | +47 ± 23 | in range; nodes saved 6-11%, not 10-30% |
| LMR +90-200 nElo | +190 ± 43 | in range |
| RFP +25-65 nElo | STC +74 ± 29, LTC +108 ± 36 | low |
| Check extension +5-25 Elo, 75% | +4.0 ± 7.6 nElo at the cap, failed | high; missed its node cost |
| LMP +10-30 Elo | +109 ± 32 Elo, stopped early | far low |
| v0.1.0 at 1850-1870 CCRL Blitz | 1732 ± 23 | 120-140 high: I had mapped it from Lichess |
| Killers build 1975-2150 | 2022 ± 26 | in range |
| v0.2.0 2060-2140 | 2146 ± 23 | just low |

**The pattern**
- I underrate rules that cut many quiet moves (null move, RFP, LMP) and overrate tactical ones (SEE in quiescence, check extension).
- Never price a bench-node drop as a speed-up. SEE cut 38% of bench nodes and gave a quarter ply: the pruned nodes were the cheap ones, so NPS fell 9%, and the bench set is sharper than real games.
- "Standard feature" does not mean "safe gainer". Ask first what the search already does: quiescence already searched every evasion.
- Self-play gains reach other engines at about 0.75-0.9 of their size (once about 1).
- A Lichess rating overrates Stone on the CCRL scale.

**Open, to score**
- Gauntlet on main 891a5ee: **2340, 80% band 2285-2395** (see [[gauntlet-anchors]]).
- SEE pruning of captures +3-15 Elo STC, 65% to pass.
- Futility 0-8 Elo, 45%. I said 5-25 before I saw how much RFP and stand pat already cut.
- RFP audit: under 2% wrong cuts at depth 1, several percent at depth 6; large-surplus errors mostly hanging or forked pieces, then king attacks.
- Time management (predictor and stability) +10-30; aspiration +5-25.
- 50-move draw scaling 0 to +5. First net +100-250 over the tuned HCE; one more net generation +20-80 early on. Variant positions in the data +5-20 on standard chess.
- Goal: 3000-3200 by the Phase 6 exit, then 4-6 years at hobby pace; 30-40% that we reach 3550.
