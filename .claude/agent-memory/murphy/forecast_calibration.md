---
name: forecast-calibration
description: Murphy's forecasts against results, the pattern in the misses, and the forecasts still open
metadata:
  type: feedback
---

Correct my first guess by this record; add a line per result.

| Forecast (self-play unless noted) | Result | Miss |
|---|---|---|
| Passed-pawn term +30-70 nElo | +26 ± 17, early stop; true 12-25 | 2-3x high |
| Killers and history +46-73 Elo | +118, early stop; true 75-110 | low |
| SEE in quiescence +60-115 nElo | +23 ± 15; true about 10-15 | 4-5x high |
| PVS +15-50 nElo | +47 ± 23 | in range; nodes saved 6-11% |
| LMR +90-200 nElo | +190 ± 43 | in range |
| RFP +25-65 nElo | STC +74 ± 29, LTC +108 ± 36 | low |
| Check extension +5-25 Elo, 75% | +4.0 ± 7.6 nElo at the cap, failed | high; missed its node cost |
| LMP +10-30 Elo | +109 ± 32 Elo, stopped early | far low |
| v0.1.0 1850-1870 CCRL Blitz | 1732 ± 23 | 120-140 high: mapped from Lichess |
| Main 891a5ee (through LMP) 2340, band 2285-2395 | 2434 ± 22 | 94 low, above the band: discounted twice |
| SEE pruning of captures +3-15 Elo | +8.2 ± 7.6 nElo, at the cap | in range |
| Aspiration windows 0-10, c.4 | +30 ± 16, early stop; true 8-20 | low; nodes 0.955 as forecast |
| Losing captures after quiets 0-12 nElo, c.5 | +27.1 ± 16.9, early stop | low: led many unhinted nodes |
| Texel per-square fit (held-out -6.9%) +15-45 | +200 ± 45 Elo, 216 games | 5-10x low: hand EG material far off |
| v0.4.0 gauntlet 2630-2720, c.2670 | 2689.6 ± 20.4 | in range, 20 low |
| Mobility STC (NPS -16.5%) -10 to +30, c.10 | +13.9 ± 9.7 Elo, 2448 games | in range |
| King safety STC +2 to +22, c.10 | +7.8 ± 6.2 Elo, 6140 games | in range |
| Shelter retry gates 55% (gain 85, halving 75) | gain passed; c overshot, STOP | halving optimistic |
| Base refit 3e-8 (loss -0.67%) +3-20, c.10 | +78 ± 30 nElo, 516 games; true ~+30-45 Elo | 3-4x low |
| Pawn structure + cache c.+13, 65% | +66 ± 27 nElo, 616 games; true ~+25-35 Elo | 2-3x low |
| Rook files c.+9, 50% | +2.3 ± 5.4 Elo, 8000, fail | 3-4x high |
| Improving STC c.+30, LTC c.+20-35 nElo | STC +55 ± 25 (732), LTC +66 ± 30 (520), early stops; true ~+40-50 | low; scaled up like RFP |
| 50-move scaling 0 to +5 | +3.1 ± 10, then -9.4 ± 13 (stopped); pooled ~-2 ± 8 | in range: ~0 |
| Reduced checks + ext. c.+5; LTC c.+8 | STC +21.7 ± 14.7 (2136), LTC +15.2 ± 16.1 (1790), early stops; true ~+10 | slightly low |
| v1.0.0 gauntlet c.2820, 2785-2860 (x0.6-0.75 of LTC +192) | 2885 ± 15 | 65 low: ~all of +192 held; factor not constant |

**The pattern**
- I underrate rules that cut many quiet moves (null move, RFP, LMP) or reorder every node (losing captures), and overrate tactical ones (SEE in quiescence, check extension).
- **Loss gain to Elo: ~10 per 0.0001 for pawns and the refit, ~1 for rook files.** A term the search finds in a move or two (rook to an open file) pays little. Refits: ask what was frozen while overlapping terms were added; undoing double counting pays every game.
- Never price a bench-node drop as speed (SEE: nodes -38%, NPS -9%).
- "Standard feature" does not mean "safe gainer". Ask first what the search already does: quiescence already searched every evasion.
- **Discount a sum of SPRT gains once, not twice.** For 891a5ee I shrank for early stops, then took 10-25% more for transfer: the gauntlet showed 0.7-0.8 of the printed sum. Use that one factor (v0.4.0: paired +187 vs LTC +256, 0.73).

**Open, to score**
- Net 1 (768->256 SCReLU, 100M) c.+180 vs v1.0.0, 20k labels +10-30 nElo, 60%.
- Time management: spending more of the clock STC +15-35, LTC +5-18; stability with score drop +5-20.
- v2.0.0 3000-3135, c.3070, >=3000 70% (v1.0.0 2885 + 120-250); Phase 6 exit 3300 at 50%.
- Cont. history +8-40 c.20 75%; at -3% NPS c.6.
- /play, 400 nodes, self-play: v1.0.0 +100-250 60%; first net +200-450 over HCE 50% (2026-12-18).
- /play variety sweep, v0.4.0 on the old picker: still fails, 85%; 15-35 moves over (v0.3.0: 58) (2026-12-20).
- Goal: then 4-6 years at hobby pace; 35-45% that we reach 3550.
