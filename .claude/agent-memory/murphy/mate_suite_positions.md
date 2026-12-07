---
name: mate-suite-positions
description: Final Phase 2 PR 6 mate suite (2026-12-07) - 13 M1, 14 M2, 8 M3 own FENs, SF19-verified complete first-move sets, all pass Stone PR 6 at 2N-1/2N+1; mutation results; what the suite cannot catch
metadata:
  type: project
---

Final suite handed to Angela/Chad 2026-12-07 for the PR 6 table test. All composed or constructed by me (hand, mirrored,
or SF-filtered random KRK/KQK placements I generated). Every FEN: legal (Stone ParseFEN round-trips it exactly), SF19
multipv (all legal moves, depth 14-16) + `go mate N` confirm mate length and the COMPLETE set of first moves mating in N.

| id | FEN | N | first move(s) | theme |
|---|---|---|---|---|
| m1-01 | `6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1` | 1 | a1a8 | back rank |
| m1-02 | `6rk/6pp/8/6N1/8/8/8/6K1 w - - 0 1` | 1 | g5f7 | smothered |
| m1-03 | `6bn/5Ppk/6pp/8/8/8/8/K7 w - - 0 1` | 1 | f7f8n | knight underpromotion (f8=Q ~0) |
| m1-04 | `3rkr2/5p2/1N6/3pP3/8/8/8/4R2K w - d6 0 1` | 1 | e5d6 | ep capture discovers mate |
| m1-05 | `8/8/8/8/8/4N3/3PPP1p/R3K2k w Q - 0 1` | 1 | e1c1 | O-O-O mates |
| m1-06 | `7k/8/5K2/8/8/8/8/6Q1 w - - 0 1` | 1 | g1g7 | Q+K; g1g6 stalemates |
| m1-07 | `r5k1/8/8/8/8/8/5PPP/6K1 b - - 0 1` | 1 | a8a1 | black back rank |
| m1-08 | `6k1/8/8/8/6n1/8/6PP/6RK b - - 0 1` | 1 | g4f2 | black smothered |
| m1-09 | `4k2r/3ppppp/8/8/8/8/5PPP/R5K1 w k - 0 1` | 1 | a1a8 | mate although black has O-O right (no castling out of check) |
| m1-10 | `6N1/8/R7/7k/5P1p/5P2/6P1/K7 w - - 0 1` | 1 | a6h6 | g2g4+ looks mate but h4xg3 ep refutes it |
| m1-11 | `k7/8/8/6PP/r3pP1K/7P/8/5n2 b - f3 0 1` | 1 | e4f3 | black ep capture discovers rook mate |
| m1-12 | `rnbq1bnr/ppppkppp/8/4p2Q/4P3/8/PPPP1PPP/RNB1KBNR w KQ - 2 3` | 1 | h5e5 | full board, my line 1.e4 e5 2.Qh5 Ke7 |
| m1-13 | `rnb1kbnr/pppp1ppp/8/4p3/4P2q/P7/1PPPKPPP/RNBQ1BNR b kq - 1 3` | 1 | h4e4 | full board black, 1.e4 e5 2.a3 Qh4 3.Ke2 |
| m2-01 | `3qr1k1/5ppp/8/8/8/8/4QPPP/4R1K1 w - - 0 1` | 2 | e2e8 | queen sac, back rank |
| m2-02 | `4r1k1/4qppp/8/8/8/8/5PPP/3QR1K1 b - - 0 1` | 2 | e7e1 | mirror of m2-01 |
| m2-03 | `3r3k/6pp/7N/8/2Q5/8/6PP/6K1 w - - 0 1` | 2 | c4g8 | Philidor smothered finish |
| m2-04 | `3k4/8/4K3/8/8/8/8/7R w - - 0 1` | 2 | h1c1 | quiet rook move, KRK |
| m2-05 | `7k/8/5K2/8/8/8/8/1Q6 w - - 0 1` | 2 | b1g1 b1b7 f6g6 | KQK, b1g6 stalemates (multi-answer row) |
| m2-06 | `7k/8/1P4K1/8/8/8/8/8 w - - 0 1` | 2 | b6b7 | quiet pawn push then promote |
| m2-07 | `8/5KPk/8/8/8/8/8/8 w - - 0 1` | 2 | g7g8q | Q promotion only (R = mate 10) |
| m2-08 | `1k6/8/2K5/8/8/8/8/7R w - - 0 1` | 2 | h1a1 | quiet rook, KRK |
| m2-09 | `k7/8/8/2K5/8/8/8/7R w - - 0 1` | 2 | c5b6 | quiet king move |
| m2-10 | `7k/6pp/4N3/8/1n6/8/8/1B2K2R w K - 0 1` | 2 | e1g1 | O-O is the key (h1f1 allows Nd3+/Nc2+, mate 3) |
| m2-11 | `5rk1/5p1p/5Pp1/8/8/8/3Q2PP/6K1 w - - 0 1` | 2 | d2h6 | quiet queen move, Qg7 hook |
| m2-12 | `2kr4/pp1n4/2p5/8/4QB2/3B4/PPP2PPP/R3K2R w KQ - 0 1` | 2 | e4c6 | Boden's pattern, white castling rights |
| m2-13 | `r3k2r/ppp2ppp/3b4/4qb2/8/2P5/PP1N4/2KR4 b kq - 0 1` | 2 | e5c3 | mirror of m2-12 |
| m2-14 | `8/6P1/8/8/8/8/2K5/k7 w - - 0 1` | 2 | g7g8r | rook underpromotion; g8=Q/B stalemate |
| m3-01 | `5rk1/5Npp/8/8/2Q5/8/6PP/6K1 w - - 0 1` | 3 | f7h6 | double check, smothered |
| m3-02 | `6k1/6pp/8/2q5/8/8/5nPP/5RK1 b - - 0 1` | 3 | f2h3 | mirror of m3-01 |
| m3-03 | `8/8/8/8/8/1k6/3K4/7q b - - 0 1` | 3 | h1e4 | KQK black, quiet queen move |
| m3-04 | `8/8/3K4/k7/8/8/4R3/8 w - - 0 1` | 3 | d6c5 | KRK quiet king move |
| m3-05 | `5rk1/p4ppp/8/1pPN4/8/3QR3/5PPP/6K1 w - b6 0 1` | 3 | d5e7 | Anastasia + rook lift Re3-h3, ep right |
| m3-06 | `4k2r/5ppp/3qr3/8/3n4/8/5PPP/5RK1 b k - 0 1` | 3 | d4e2 | Anastasia mirror, black, black O-O right |
| m3-07 | `8/4k3/2Q3K1/8/8/8/8/8 w - - 0 1` | 3 | c6d5 | KQK centre king, quiet queen |
| m3-08 | `8/8/8/8/8/8/R3K3/7k w - - 0 1` | 3 | e2f2 | KRK quiet king move, corner |

Spare verified rows: `r5k1/5ppp/8/8/8/8/1Q3PPP/1R4K1 w` M2 b2b8; `5rk1/5ppp/8/3N4/8/3QR3/5PPP/6K1 w` M3 d5e7 (+ its
mirror d4e2); `.../4K2R w K` Anastasia M3 d5e7; `8/7k/8/5K2/8/8/R7/8 w` M3 f5f6; `8/8/8/5Q2/8/8/6k1/4K3 w` M3 f5g4.

Results on Stone (my scratch qsearch emulation AND a copy of Chad's PR 6 commit 62d3159): all 35 pass at 2N-1 and
2N+1. Heaviest: m3-06 d7 5.3M nodes, m3-05 d7 3.6M (Chad's ordering); suite ~1.6 s.
Facts learned:
- Every mate in N is reachable at 2N-1 under the PR 6 rules (last mating move is played at a depth-1 node; the mated
  node is in check in qsearch). Mates whose tail is captures (m2-01, m2-02, spare b2b8) are seen already at depth 1:
  never assert "no mate below 2N-1".
- Mutations: qsearch ignoring check, or not scoring mate -> every row fails at 2N-1. Captures-only evasions -> false
  mates / +Infinity scores, 30+ rows fail. Stand-pat in check is NOT caught (mate detection precedes it).
- Unordered qsearch at depth 1 on Kiwipete: 63M nodes (48 s). MVV-LVA: ~1-2k. Ordering is what bounds depth-1 time.

**Why:** licence-clean regression gate for the PR 6 evidence rule (roadmap "first search's evidence").
**How to apply:** if a row fails, suspect the engine, not the position. Re-derive depths if check extensions or
pruning arrive (Phase 4). Related: [[search-core-positions]], [[perft-edge-positions]], [[phase2-design-judgments]].
