---
name: review-process-judgments
description: My 2026-12-07 advice on the standard game review (thresholds, replay-based classification, EPD regression suite, cycle, PR order) - check whether it held up
metadata:
  type: project
---

Advice given to Angela 2026-12-07 when the owner asked to professionalise the improvement cycle.

- **Live data cannot measure a change.** Lichess games are for bugs, lag/time, opening holes, test positions,
  rating trend. ~50 games/week gives about +-100 Elo at 95%; only SPRT measures changes.
- **Flag thresholds:** expected-score drop (reference WDL) >= 0.10 mistake, >= 0.20 blunder; skip moves where
  reference |eval| > 4 on both sides of the move. Eval blindness: |Stone - reference| >= 1.5 pawns on 3+
  consecutive Stone moves. Opening: Stone <= -0.7 by move 12.
- **Classification by replay, not by eye:** rerun Stone on the FEN at its own depth (bug if the result differs
  or contradicts a short mate), at 10x nodes (finds it = search), still misses (eval), budget/clock shortfall (time),
  before move 12 with no tactic (opening).
- **Pattern rule:** bugs count at 1; a class counts at 3+ games vs different opponents in a batch of >= 30 games.
- **Suite:** EPD with bm/am, id = Lichess game ID + ply, class tag, split tactical vs judgment; solve rate at fixed
  nodes is information, never a gate; keep a position only if reference margin >= 1 pawn between best and second.
- **Order:** v0.1.0 -> SPRT script -> review skill v1 -> gauntlet -> Phase 4. Brief claimed the Phase 2 book is UHO;
  it is 8moves_v3 (scripts/fetch-book.sh), UHO only after LTC draw rate > 50%.

- **Follow-up same day (chad's Go tooling design):** I retracted "about a day"; a SAN/PGN parser makes
  v1 ~3.5 d (notation, uciclient, gamereview + oracle columns, skill); positionsuite deferred to Phase 4 start.
  Oracle 1M nodes all plies, 10M multipv 2 on flagged moves only. Classification by hand in v1. SPRT model:
  normalized Elo, pentanomial, paired openings (CONTRIBUTING.md did not pin a model); bounds unchanged.

**Why:** baseline for judging whether this process produced useful findings. **How to apply:** after the first
2-3 batch reviews, record which thresholds were too noisy and whether replay classification matched later SPRT
results. Related: [[lichess-golive-review]], [[first-search-evidence-review]].
