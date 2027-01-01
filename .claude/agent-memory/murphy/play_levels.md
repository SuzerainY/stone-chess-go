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
- v2.0.0 net (2026-12-30): pure h1 was +310-321 against v0.3.0 at 400, so Club needed s 0.09; the slope there was about -3,200/unit, double my -1,650. A better eval steepens the knob. Strong club fell from 4,000 to 860 nodes.
- Style read (v2.0.0): the glance's signature error is a capture into a recapture, such as a rook for a defended pawn, about one per Club game. It never walks into an avoidable mate in 1, even at Beginner, because mate scores pass through the glance. At T 40, Club beat Casual head to head by less than the anchor implied (147 against 216), since both levels make that error. Moving Club to T 60 with s 0.06 cut its glances and widened the head-to-head gap to 200 ± 39. A higher T is the lever for separating levels in style. Second read (T 60): Club also ignores threats (it leaves a queen or rook en prise), which reads as more human. It still gives up a whole rook in won endings now and then. Endgame blunder rates above the opponent's were about 1.5 sd: the 400-node opponent reaches depth 2 in endings.
- **Ties in won positions make it wander.** A softmax over mate scores (2000 - N) tied mate in 1 with mate in 3 (fixed in site #49). The ±1500 score clamp did the same in won endings: every winning move read alike and the picker drifted without progress; a conversion mode fixed it. Test any picker on positions with several mating lines and on won endings.
- Level-ending ceiling +20 held: v0.3.0 scored test cases 2, 4, 5, 6 within ±4 at 49-51k nodes (2026-12-18). Recheck on a new net.

Related: [[stone-weaknesses]], [[forecast-calibration]].
