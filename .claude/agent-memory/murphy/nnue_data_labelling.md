---
name: nnue-data-labelling
description: My 2026-12-09 call on Phase 5 NNUE training data - nodes not depth, Stone-only labels after Phase 4 + Texel, net 1 = half Lichess-game positions half self-play, WDL from self-play only, no Stockfish/Lichess evals as labels, WDL from own games, first-net spec and evidence sources
metadata:
  type: project
---

Owner proposed "train only on Stone's own evals at depth 6-8" (he read depth 6-10 is best). My answer to Angela,
2026-12-09 (estimates, to be checked by SPRT when Phase 5 starts):

**Evidence found (2026-12-09):** nnue-pytorch wiki "Training datasets": SF-generated data "depth 9 still seems to be
the sweet spot"; `nodes5000pv2_UHO` (5000 nodes/move) gave "the best playing nets" for UHO, on par otherwise; Lc0
data beat SF data, but Lc0-only was worse than SF-data-first-then-Lc0 retrain. SF12 (first NNUE, SF-HCE-labelled
data) ~+100-130 over SF11 (Lichess/chess.com; Kaufman 1-thread +116, 500 games). talkchess p=976198: ~5k node
hard limits, 7-12 random plies, capture filter; few million positions beat HCE with tiny nets, ~1B for mid-size;
training on SF/Lichess/Leela evals "widely described as a shortcut", frowned on. Stormphrax: zero-knowledge from a
random net. Lichess eval DB (database.lichess.org, 2026-12-09): 418,731,891 positions, CC0, per eval `knodes` and
`depth`, made in users' browsers by "various flavours of Stockfish"; FEN has no move counters; no game results.

**My calls:**
- "Depth 6-10" is SF folklore about SF's own labels; for Stone the measure is a fixed soft-node limit (5k start),
  because Phase 4 pruning changes what "depth 8" means and nodes give predictable cost and deeper endgames.
- Never label with today's no-TT/no-pruning Stone: labelling starts after Phase 4 exit + Texel HCE.
- Labels from Stone only. Lichess evals not used as training labels (mixed SF versions = mixed cp scales,
  analysed-by-humans position bias, no WDL, and the lineage/originality stain carries into every later net).
  Lichess games used for opening starts only. This contradicts roadmap P4 item 2 and the Phase 5 "with
  Lichess's CC0 evaluations for the first net" line: flagged to Angela as a roadmap change.
- Data = self-play games (both labels and WDL from Stone), starts from Lichess positions at ply ~8-16 plus random
  plies; human game results are too noisy for the WDL term.
- First net: 768->128/256 x2, ~100-200M filtered positions, WDL sweep 0/0.25/0.5 (expect 0.25-0.4 best), scale K fit
  like Texel. Est. +100 to +250 over the Texel HCE (moderate-low confidence). Gens: N1 self-play -> N2, drop HCE data
  after 2-3 gens, rescore old positions with newer nets.
- Measurement: equal-compute A/B (5k x N vs 20k x N/4) by SPRT settles quantity vs depth for Stone.

**Changed my mind partly, 2026-12-09 (after chad's data facts):** net 1 = ~50% positions from Lichess rated
games (blitz/rapid/classical, both >= 2000, ply >= 16, 4-8 per game, usual filters) + ~50% Stone self-play; every
score label from Stone at the same soft node limit; WDL only from self-play results (human results reflect later
human blunders, not the position; allowed only if an SPRT shows they help). Keep 5k soft nodes as the start, but
compute is not binding at 100-200M positions (my arithmetic: 100M x 20k nodes ~9 h on 15 threads at ~5 Mnps), so
the first test is equal-POSITIONS 5k vs 20k, not equal-compute. Lichess eval file: dropped from the roadmap
(not labels, not a position source; a diagnostic set only if a concrete question needs it). Agreed chad's Phase 4
TT constraint (per-Searcher TT, O(1) generation clear).

**Owner asked 2026-12-09 "top-tier HCE first?" My call: no.** Teacher quality bounds net 1, not the lineage, as
long as WDL comes from real game outcomes (zero-knowledge Lc0/Stormphrax prove the ceiling is not set by the seed).
Owner's SF premise wrong: SF nets since SF14 (2021) are trained mainly on Lc0 data. Lineage breaks only where the
correction signal is cut: score-based win adjudication in data-gen (bakes +555 false wins into WDL), hidden state
the 768 inputs can't see (halfmove scaling is score x (200-hm)/200, starts at 0: accepted Angela's fix = label
with scaling off + scale net output in play; plus a cut at hm >= 70 because search still sees the 50-move draw),
position classes self-play never reaches, Lichess half has no WDL. Proposed: no HCE work beyond the Phase 5 list,
TB/draw-rule-only adjudication, halfmove filter, optional gen-1 A/B (untuned vs Texel teacher, same positions).
Est: extra generation +20-80 early, WDL sweep saves 20-50, top-tier HCE -> net 3+ ~0-20. Record if A/B is run.

**Why:** the first dataset decision fixes the nets' lineage for good. **How to apply:** when Phase 5 data results
arrive, record whether 5k nodes, the WDL value and the +100-250 estimate held. Related: [[phase2-design-judgments]],
[[gauntlet-protocol]], [[conversion-and-gauntlet]].
