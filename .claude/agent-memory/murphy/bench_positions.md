---
name: bench-positions
description: PR 11 bench set (2026-12-07) - 48 own FENs with labels, depth 5 recommendation, measured node counts/timing, SF+Stone perft verification
metadata:
  type: project
---

Bench set I gave Angela for Phase 2 PR 11 (`stone bench` switches to the real search), 2026-12-07.
All own positions: 26 reached by my own move lines from startpos (FEN taken from Stockfish `d`), 22 constructed.
Every FEN accepted by Stockfish 19 (which rejects "king can be captured"), round-trips exactly through SF `d`,
and Stone's `go perft 1` and `go perft 2` match SF on all 48 (Stone built from feat/time-management 3fe67ca).

Measured on the 5800X with a scratch probe over that search (fresh Searcher per position, untimed, depth limit):
- depth 4: 2,288,029 nodes, 0.44 s
- **depth 5: 13,333,455 nodes, 2.42-2.50 s (~5.4 Mnps), deterministic over 3 runs. Recommended.**
- depth 6: 89,314,670 nodes, 15-23 s (too slow for the 2-5 s target)
- At depth 5, 95.5% of nodes are quiescence entries (incl. horizon leaves); 704,138 in-check quiescence evasion nodes.
- Heaviest at depth 5: hedgehog 2.0M, two-knights 1.27M, carlsbad 1.21M; lightest promotion-race 2,425.
- The exact count will differ if Chad's bench reuses one Searcher or orders differently; his number is the truth.

Depth-5 behaviour worth knowing: mate-in-3 scores 31995 (mate found, 2N-1); mate-in-4 is not found at depth 5
(plays h1g1, needs depth 7); underpromotion-fork plays e7e8n; Muzio root is in check (3 legal moves).

```
rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1|startpos
r1bqk2r/ppp2ppp/2n2n2/2bpP3/2Bp4/2P2N2/PP3PPP/RNBQK2R w KQkq d6 0 7|ep-castling
r1b2rk1/2q1bppp/p2p1n2/npp1p3/3PP3/2P2N1P/PPBN1PP1/R1BQR1K1 b - - 2 12|ruy-closed
r1bq1rk1/ppp1n1bp/3p1n2/2PPp1p1/4Pp2/2NN1P2/PP1BB1PP/R2Q1RK1 w - - 0 14|kid-closed
2kr1bnr/pp1b1ppp/1q2p3/n2pP3/2pP4/P1P2N2/1P1NBPPP/R1BQ1RK1 w - - 6 10|french-advance-opposite
r1b2rk1/pp1nqppp/2p5/4p3/2BP4/2R1PN2/PP3PPP/3Q1RK1 w - - 0 13|qgd-orthodox
rn1q1rk1/2p1bppp/p3pn2/1p6/3Pb3/5NP1/PP1BPPBP/RNQ2RK1 b - - 5 11|catalan-open
r2q1rk1/pb3ppp/1p1bpn2/2ppNn2/3P1P2/2PBPQ2/PP1N1BPP/R3K2R b KQ - 4 12|london-stonewall
r4rk1/1bqnbppp/pp1ppn2/8/2PQP3/1PN2NP1/PB3PBP/R2R2K1 w - - 3 13|hedgehog
r2qr1k1/3b1ppp/2pb1nn1/3p2B1/3P4/2NBP3/2Q1NPPP/1R3RK1 w - - 0 17|carlsbad
r1bqr1k1/p1n2pbp/1p1p1np1/2pP4/P3P3/2N2P2/1P1NB1PP/R1BQ1RK1 w - - 0 13|benoni
r1bq1rk1/pp3ppp/2n1pb2/3n4/3PB3/2N2N2/PP3PPP/R1BQR1K1 b - - 7 11|iqp-panov
2r2rk1/1q3ppp/p3p3/1p1n4/3P4/P2Q1N2/1P3PPP/2R2RK1 w - - 0 22|iqp-heavy-pieces
r2q1rk1/3nbppp/p2pbn2/4p1P1/1p2P3/1NN1BP2/PPPQ3P/2KR1B1R w - - 0 13|najdorf-opposite
3q1rk1/pp1bppb1/3p1np1/7p/2rNP1PP/2N1BP2/PPPQ4/1K1R3R b - - 0 15|dragon-opposite
r3k2r/pp1n1ppp/2p1pn2/q4b2/1bBP4/2N2N2/PPPBQPPP/2KR3R w kq - 4 10|scandi-long-castle
r2q1rk1/5pbp/p1npb3/3Np2Q/2B1Pp2/N7/PP3PPP/R4RK1 w - - 1 16|sveshnikov
r1b1k1r1/ppq1np1Q/2n1p3/3pP3/3p1P2/P1P5/2P1N1PP/R1B1KB1R b KQq - 0 11|winawer-open
rn3rk1/pp2ppbp/6p1/8/3PP1b1/5N2/q2BBPPP/1R1Q1RK1 w - - 2 13|grunfeld-pawngrab
r1b1k2r/p1q2pp1/2pb1n1p/n7/8/3N4/PPP1BPPP/RNBQK2R w KQkq - 1 13|two-knights-gambit
r1b1kb1r/ppp2pp1/2p5/4Pn1p/8/2N2N1P/PPP2PP1/R1B2RK1 w - - 0 11|berlin-queenless
r5k1/1p3ppp/2p1bn2/p7/P1P5/1P1P1P2/4R1PP/4R1K1 w - - 0 28|rooks-v-rook-minors
r1b2rk1/ppqn1ppp/2n1p3/2bpP3/8/2PB1N2/PP1N1PPP/R1BQ1RK1 w - - 1 11|greek-gift-unclear
r1bq1rk1/pppn1ppp/4p3/3pP1N1/1b1P4/2NB4/PPP2PPP/R2QK2R w KQ - 0 9|greek-gift-wins
r4rk1/1b3ppp/p3pn2/1p6/3q4/P1NB4/1PQ2PPP/3R1RK1 w - - 0 20|discovered-attack
rnb1kbnr/pppp1B1p/8/4q3/5p2/5Q2/PPPP2PP/RNB2RK1 b kq - 0 8|muzio-in-check
3r2k1/p4ppp/1pn5/q5N1/8/1Q6/P4PPP/4R1K1 w - - 0 24|mate-in-3-backrank
5r1k/6pp/8/3Q2N1/8/8/6PP/7K w - - 0 1|mate-in-4-smothered
1r4k1/1P3ppp/4b3/8/8/2p2N2/5PPP/2R3K1 w - - 0 30|passers-promotion
1r3rk1/P4ppp/8/8/8/8/5PPP/R5K1 w - - 0 30|promotion-capture
8/1P4k1/8/8/8/8/5p2/2K5 w - - 0 1|promotion-race
8/2q1P3/5k2/8/8/8/3P4/6K1 w - - 0 1|underpromotion-fork
8/pp3k2/2p5/5p2/1P3P2/P1K5/6PP/8 w - - 0 35|pawn-majorities
8/1p4p1/1k3p1p/8/PP1K3P/6P1/8/8 w - - 0 38|pawn-qside-majority
8/1p3pk1/p5p1/8/P1r5/5P2/5KPP/1R6 w - - 0 30|rook-4v4
2K5/2P1k3/8/8/8/8/7r/3R4 w - - 0 60|rook-lucena
8/8/4k3/1R6/P5p1/6K1/8/r7 b - - 0 55|rook-apawn
8/3k1p2/2p1p1p1/1pPnP3/1P1P2P1/4BK2/8/8 w - - 0 40|knight-v-bad-bishop
8/5k2/4bp2/p3p1p1/P3P1P1/2B2K2/8/8 b - - 0 45|opposite-bishops
8/5pk1/4n1p1/1P1N3p/7P/5PP1/5K2/8 w - - 0 42|knight-outside-passer
8/2k5/1p2bn2/p1p3p1/P1P3P1/1P2B3/4BK2/8 w - - 0 35|bishops-v-bishop-knight
8/6k1/8/1P6/8/5K2/q7/4Q3 w - - 0 50|queen-pawn-v-queen
8/5pk1/6p1/8/2r5/6P1/5PK1/3Q4 w - - 0 50|queen-v-rook
6k1/5pp1/7p/8/2Q5/6P1/1q3PKP/8 w - - 0 40|queen-endgame
8/8/8/8/8/2Q5/p5K1/1k6 w - - 0 60|queen-v-rookpawn-stalemate
8/8/8/3k4/8/8/8/4K2R w K - 0 1|krk-castling-right
8/8/8/8/4k3/8/8/2Q3K1 w - - 0 1|kqk
8/8/3k4/8/8/8/8/2BNK3 w - - 0 1|kbnk
```

SF depth 20-24 facts: mate-in-3-backrank = M3 (Re8+ Rxe8 Qxf7+ Kh8 Qxe8#); mate-in-4-smothered = M4
(Nf7+ Kg8 Nh6+ Kh8 Qg8+ Rxg8 Nf7#); greek-gift-wins +7.7 (Bxh7+); greek-gift-unclear +0.24; discovered-attack
+6 (Bxh7+ wins Qd4); underpromotion-fork +7 only with e8=N+; promotion-race, promotion-capture,
queen-v-rookpawn-stalemate, queen-endgame are draws (0.00); rooks-v-rook-minors -1.29.

Mistakes I caught while building it (lessons): a first queen-endgame draft left Qa2 hanging to Qc4 on the diagonal;
a first KQK draft had the queen checking the king with White to move (illegal); KN+rook-pawn and lone-N
underpromotions are draws, so the fork needs a non-rook pawn left. Always SF-check every hand-built FEN.

**Why:** the bench count is the project's search fingerprint; the set must stay meaningful through Phase 4.
**How to apply:** when the bench depth is raised (Phase 4 TT/pruning will cut nodes several-fold), re-time it and
keep the set; pawn endings (pawn-majorities, pawn-qside-majority) are the zugzwang canaries for null-move.
Related: [[mate-suite-positions]], [[phase2-design-judgments]], [[perft-speed-judgment]].
