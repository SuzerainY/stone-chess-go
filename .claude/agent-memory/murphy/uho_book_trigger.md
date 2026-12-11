---
name: uho-book-trigger
description: 2026-12-09 my call on when SPRTs switch from 8moves_v3 to a UHO book - trigger 60% LTC game draws then calibrate, model numbers, DrawRatio pitfall, book choice, calibration design
metadata:
  type: project
---

Owner asked (2026-12-09) when SPRTs switch from balanced 8moves_v3 to UHO. Roadmap already said "switch to
UHO_Lichess_4852_v1 once LTC draw rate passes about 50%" (since PR #26). My call: 50% is early but harmless;
make it a **calibration trigger at 60% LTC game draw rate**, and switch only if the calibration shows a gain.

**Baseline data (STC 8+0.08, self-play, 8moves_v3):** sanity 1082/4528 = 23.9% game draws; slot check
1108/5000 = 22.2% (63% of draws are 3-fold, 17% insufficient material, 17% 50-move). fastchess "DrawRatio" there
was 70.16%: that is the pentanomial MIDDLE-BUCKET share (1754/2500 pairs), NOT the draw rate. Anyone reading
DrawRatio as the trigger would have fired it on day one. DD pairs ~13% of pairs (WL/DD 4.46). No LTC data yet.

**My model (scratchpad, Davidson-style draw margin, independent games within a pair, pentanomial efficiency):**
games ratio balanced/unbalanced at the best window: 1.00 up to ~55% balanced draws, 1.07 at 65%, 1.16 at 70%,
1.30 at 75%, 1.53 at 80%, 1.92 at 85%, 3.3 at 92%. Optimum window always lands at ~50% draws on the UHO book
(matches Pohl's 45-60% advice). A fixed +1.1 window at today's 22% costs ~20% MORE games. Real chess likely gains
more than the model at high draw rates (dead-drawn balanced positions), so treat it as a lower bound there.

**Book:** UHO_Lichess_4852_v1.epd (official-stockfish/books, repo CC0-1.0, 2.63M EPD positions, 1.46M White /
1.17M Black to move, 2-16 plies; Fishtest standard). sprt.sh hard-codes format=pgn: needs format=epd at switch.
Milder candidate if 4852's self-play draw rate is < ~40% at our level: UHO_XXL_+0.80_+1.09.pgn (same repo, 261k,
White to move). UHO 2024 (sp-cc.de) rejected: not in the CC0 repo, "(C) 2024 Stefan Pohl", no licence.
"4852" meaning is undocumented; I could not confirm it. SF discussion #5079: ~25% of 4852's first 500 positions
too lopsided for a 2:1 node handicap to swing a pair even for SF; maintainers kept it.

**Rules I gave:** one book for STC and LTC, switched together; gauntlet stays 8moves_v3 forever; SPRT/gauntlet
PGNs are never training data; trailer must name the book; never sum or compare nElo across the switch; re-base
the +100 nElo gauntlet trigger by the calibration nElo ratio; patches touching draw scaling / fortress / 50-move
get an extra balanced-book STC nonreg. Calibration = time-odds probe (2x time) + one reverted eval gainer, same
binaries on both books, decide by (nElo_UHO/nElo_bal)^2 >= 1.3 at LTC and >= 1.0 at STC. Then a 2000-game
main-vs-main smoke run on the new book (EPD, Black-to-move starts, no faults).

**Corrections I made to my own advice in Angela's PR review (d79d3a7, 2026-12-09):** nElo SE depends only
on pairs (~245/sqrt(pairs)), whatever the book. So the 2000-game self-check is +-15 at 95%, not +-10. A single
reverted eval gainer (~5-10 nElo) can't measure a ratio at 3000 pairs: use a big eval probe (the previous net,
>= ~40 nElo) with a "not worse" rule (>= 0.8). Pool the trigger by games (>= 6000 LTC games), not "3 SPRTs of
>= 2000 each" (short SPRTs would never qualify). Gauntlet before the switch so no +100 sum spans two books; re-base
it with the STC time-odds nElo ratio. Chad asked 4852 vs UHO_4060_v4: kept 4852 (Fishtest's book, 10x larger,
both colours, Lichess origin); 4060_v4 is 241,670 White-to-move EPD with an undocumented window.

**Where Stone hits it (estimate, low confidence):** LTC 60% around 2900-3200 CCRL, after the first NNUE (v2);
STC later. Not in Phase 4.

**Why:** at top-100 strength SPRT games are the binding constraint ([[goal-top100-versioning]]).
**How to apply:** once LTC SPRTs exist, record their game draw rate per strength step; check my 2900-3200
estimate and the model's crossover against the real calibration and correct this note. Related: [[sprt-reading]],
[[gauntlet-protocol]].
