---
name: level-calibration
description: Measured Elo of the site's horizon levels (Beginner, Casual) by knob share; before re-setting them or changing the picker
metadata:
  type: project
---

Measured 2026-12-21, v0.4.0 under the level engine, anchor v0.3.0 at 400 nodes (the clubs' Club).

- **h1/h3 (K 4, T 40) can't reach Club − 250:** pure h1 gave −69; a depth-2 reply search outplays 400 nodes.
- **h0 is steep:** Casual (h0 s / h1 1−s) fell about 1,640 Elo a unit of s at low s (0.05 −176, 0.10 −276), set at 0.09 (−252). Beginner against Casual (K 6, T 80) goes flat above 0.19; set at 0.21 (−268).
- A chess-view guess was 3x off; screen two points first.
- Ties between mate distances (2000-N) made levels miss mates until #49. Blunders/40: Casual 7.85, Beginner 8.69; a level's opponent blunders less (5.4-5.6) in lopsided games, so compare within games.
- Round confirmations to 0.01 on h0 knobs: 0.05 is ~90 Elo on Casual.
- **v1.0.0 (2026-12-25), 3 cores:** Casual drifted +54 at 0.09 and re-set to 0.12 (slope -1,770); Beginner kept 0.21 at -228 once Casual weakened. Strong club +124 at 6,000 -> 4,000 (209 Elo/doubling, so the 120 guess undershoots N by ~1.4x). Club +28.7 at 260, at its floor.
- **Wall times (v1.0.0):** club bracket 8 min, confirm 10; Casual 5 and 7; Beginner 600 games 22 min on 1 core; gamereview -jobs 3 about 0.4 min a game. The whole window fit in 5 h.
- A short timeout that also covers spawning Node fails at 100% load; time answers after the handshake (site PR, 2026-12-25).
- **Conversion mode (site fix/conversion-mode, 2026-12-26):** won-but-not-won games fell from Beginner 21/109, Casual 36/77 (anchor) to 1/107, 0/51; won suite 72/160 -> 160/160. Elo moved little: Casual -226.7, Beginner -233.7. A whole 600-game stage takes 5 min (Casual) and 13 min (Beginner) on one core.
