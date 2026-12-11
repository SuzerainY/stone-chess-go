---
name: variants-and-budget
description: 2026-12-09 Chess960/DFRC/Chess324 calls (CCRL variant lists verified, data mix, timing, pitfalls) and $50-100/month rented-compute priorities
metadata:
  type: project
---

Owner decided 2026-12-09: Chess960 in, Chess324 wanted, $50-100/month for rented servers, mini PC stays bot host.

**CCRL variant lists as I read them 2026-12-09 (computerchess.org.uk/ccrl/, index links 40/15, Blitz, Chess960, 40/2 Archive, Chess324, DFRC):**
- Chess324 list exists (owner was right): Basti, restarted from scratch Aug 2026, last update 2026-08-23; 2'+1" on i7-4770K equiv; Chess324.pgn reversed sides; 5-man TB adjudication; 256 MB. Only 26 rated (lowest Tcheran 3662). Same-engine offset vs CCRL Blitz median +18, so entry ~3650+ Blitz in practice.
- "Chess960" = CCRL 40/2 FRC: 40/2 repeating, no books, random openings switched sides; 157 best versions, single-CPU filter returns the same 157. #100 Naum 4.6 3090 (Blitz 3048); scale near Blitz at ~3000, +100-250 above Blitz at 3400+. So FRC top-100 ~ 3050 Blitz.
- DFRC list: 30"+0.3", DFRC_4852_v1.epd, 14 rated, last update 2025-11-30 (Basti "resurrecting", Aug 2026). White score 59.8% (FRC 54.1%, C324 57.0%).
- Not found: CEGT or other 960/324 lists; how cutechess runs Chess324 (standard+FEN vs fischerandom).

**My calls:** variant data share set by standard-book SPRT at equal positions; net 1 standard-only; Chess324 starts need no 960 code (K e1, R a1/h1) so generate them as a separate source in the first run; 960/DFRC support before net-2 data run; DFRC dominates 324 for diversity once supported. Est +5-20 standard Elo at nets 2-4 (unchanged), 0-10 for 324. No ranking goal for variant lists. Budget: node-limited data-gen is hardware-independent, so rent it in bursts; SPRT relative so OK on dedicated rented cores; gauntlets stay on the 5800X. Money matters most from Phase 6 (testing throughput), little in Phase 5.

**Changed my mind 2026-12-09 (chad's design):** accepted PR A (king-takes-rook encoding refactor, bench-identical) in Phase 4 before the TT, since every later heuristic would need a castling audit; PR B (960 FEN/UCI/perft) before the Phase 5 datagen tool. Conditions I set: every `Move.String()` consumer moved to one mode-aware text function in PR A (gamereview replay/oracle compare and randommover used String() as UCI text: e1h1 to a standard-mode oracle silently desyncs), GenerateNoisy never yields castling, history aliasing [King][h1] accepted (Stockfish uses the same encoding). Start picker k: standard startpos 8+{0,1}, Lichess opening 2+{0,1}, Chess324 6+{0,1}, DFRC 4+{0,1}; filter |score| > 300 at 5k nodes; generation weights 70/20/10 standard/DFRC/324, net 1 trained standard-only.

**PR A review 2026-12-09 (1df36b2):** approved chess-wise; accepted Move.String() as the one text function (it derives e1g1 from direction). Asked to drop 960-geometry String cases (g1g1, b1c1, c8c8) from PR A's test: wrong UCI in 960 and b1c1 collides with a plain king move. Speed -1.3..-2.5% bench NPS (control -1.1% placement): accepted, no SPRT. My rule: 1% NPS ~ 0.6-0.9 Elo at this level (doubling ~ +60; revised 2026-12-10 to 70-110 at STC, see [[speed-elo-judgments]]); a [-5,0] SPRT cannot see 1 Elo, so speed-only refactors with identical bench are judged by NPS, not games.

**Why:** fixes data lineage and compute plan. **How to apply:** when the first mix SPRT runs, record the share and result here; correct the estimate. Related: [[nnue-data-labelling]], [[goal-top100-versioning]], [[gauntlet-protocol]].
