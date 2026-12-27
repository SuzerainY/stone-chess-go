---
name: play-levels
description: What node-limited /play levels and the move picker taught; read before forecasting a level, a picker change or /play drift
metadata:
  type: feedback
---

**Depth at low nodes (v0.3.0, cold table, Hash 64):** at 400 nodes the median completed depth is 1 in openings and middlegames (13 of 30 reach 2) and 2 in endings; at 10k, 5 and 7. Depth 1 always completes, so Club sits at the floor: a stronger eval needs the horizon picker, not fewer nodes. Open forecast: node-only floor 1200-1500 Lichess blitz.

**Drift between versions (node-limited self-play)**
- v0.2.0 vs v0.3.0: -45 at 400 nodes, -280 at 10k. Club barely sees search features and moves with eval (v0.4.0 +106 at 400, +132 at 10k).
- v0.4.0 re-set (2026-12-21): Strong club crossed at 5,978, 192 Elo/doubling (my 5,000-6,500 held). Club crossed near 213, about 79 Elo/doubling; I forecast 250-320, wrong. At the depth-1/2 floor a node doubling buys less, not more.
- v1.0.0 (2026-12-25): I forecast Club +100-200; it came in +29 at 260, Strong club +124. An eval gain shows little at depth 1-2.

**The picker**
- Picker-level games take seconds, since every root move is searched: my v1.1 ladder CPU guess was 10x low.
- Knob (2026-12-21): I put Casual's crossing near s 0.3; it was 0.09 (about -1,650 Elo per unit of glance share). Pure h1 at K4/T40 was -69 against v0.3.0 Club, not stronger as I had said.
- **Ties in won positions make it wander.** A softmax over mate scores (2000 - N) tied mate in 1 with mate in 3 (fixed in site #49). The ±1500 score clamp did the same in won endings: every winning move read alike and the picker drifted without progress; a conversion mode fixed it. Test any picker on positions with several mating lines and on won endings.
- Level-ending ceiling +20 held: v0.3.0 scored test cases 2, 4, 5, 6 within ±4 at 49-51k nodes (2026-12-18). Recheck on a new net.

Related: [[stone-weaknesses]], [[forecast-calibration]].
