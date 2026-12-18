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
| Phase 4 after v0.2.0, +130-300 against engines | +309 ± 37 paired (v0.3.0) | at the top: low again |
| Main 891a5ee (through LMP) 2340, band 2285-2395 | 2434 ± 22 | 94 low, above the band: discounted twice |
| SEE pruning of captures +3-15 Elo, 65% | +8.2 ± 7.6 nElo, passed at the cap | in range |
| Aspiration windows 0-10 Elo, centre 4, 60% (first said 5-25) | +30 ± 16 Elo, stopped at 1,008 games; true perhaps 8-20 | low; nodes 0.955 as forecast |
| Futility 0-8 Elo, 45% | missed its time gate, parked, no games | Elo not scored |
| Losing captures after quiets 0-12 nElo, centre 5, 45% | +27.1 ± 16.9, stopped at 1,622; first-move cutoffs 82% to 91% | low: missed how often a losing capture led unhinted nodes |
| Unfinished depth's move +1-8, 50% | dropped at its gate: 18 of 1,000 moves differed, 40 needed | Elo not scored; the case was rarer than assumed |

**The pattern**
- I underrate rules that cut many quiet moves (null move, RFP, LMP) or reorder every node (losing captures), and overrate tactical ones (SEE in quiescence, check extension).
- Never price a bench-node drop as a speed-up. SEE cut 38% of bench nodes and gave a quarter ply: the pruned nodes were the cheap ones, so NPS fell 9%, and the bench set is sharper than real games.
- "Standard feature" does not mean "safe gainer". Ask first what the search already does: quiescence already searched every evasion.
- **Discount a sum of SPRT gains once, not twice.** For 891a5ee I shrank the gains for early stopping (about 350 Elo to 236), then took 10-25% more for transfer to other engines. The gauntlet gain was +251 ± 34 on the anchors shared with v0.2.0 (games only), and 288 by subtraction: 0.7-0.8 of the printed sum. Use that one factor.

**Open, to score**
- RFP audit: under 2% wrong cuts at depth 1, several percent at depth 6; large-surplus errors mostly hanging or forked pieces, then king attacks.
- Time management: spending more of the clock STC +15-35, LTC +5-18; stability with score drop +5-20.
- Tuned HCE (v1.0.0, whole Phase 5 eval list) +60-180 over v0.3.0's 2491 gauntlet; I proposed its band move to 2550-2700 (2026-12-17).
- v1.0.0 (tuned HCE) 2570-2680, centre 2610; v2.0.0 2650-2850, centre 2750 (Go scalar inference eats part of the net's gain); Phase 6: 3000 at 85%, 3200 at 55% (2026-12-17).
- Cont. history: +8-40, centre 20, 75%; after warm nodes -1-2%: 0-25, centre 10, 50%.
- 50-move draw scaling 0 to +5. First net +100-250 over the tuned HCE; one more net generation +20-80 early on. Variant positions in the data +5-20 on standard chess.
- Node-only floor (depth 1 + quiescence) against humans: 1200-1500 Lichess blitz. My web spec put "Beginner" on nodes alone: wrong (2026-12-17).
- Goal: 3000-3200 by the Phase 6 exit, then 4-6 years at hobby pace; 30-40% that we reach 3550.
