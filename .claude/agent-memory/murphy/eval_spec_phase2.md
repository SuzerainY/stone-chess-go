---
name: eval-spec-phase2
description: My Phase 2 PR 4 HCE spec (2026-12-06) - material, formula PSTs, mop-up, bishop pair, tempo, drawish scale, 39 verified test FENs with reference values
metadata:
  type: project
---

Spec I gave Angela for internal/eval (Phase 2 PR 4), 2026-12-06. Frozen at the bench switch (PR 11) until Phase 5 Texel.
Not copied from any table; all values my own. Check against what Chad merged before relying on it.

Coordinates: f, r in 0..7 (a=0, rank1=0), r relative to the piece's side (Black: r' = 7 - r, same file).
cd(x) = max(3-x, x-4) (0 for d/e or 4th/5th rank, 3 for edges). ring = 3 - max(cd f, cd r); c = 2*ring - 3 (-3..3).
M = knight moves from the square on an empty board (popcount KnightAttacks).

Material MG/EG: P 85/110, N 320/290, B 330/310, R 470/520, Q 950/950. Phase N=B=1 R=2 Q=4, cap 24.
PST MG / EG:
- P (ranks 2-7 only): MG = 3(r-1) on files c-f + 5*min(r-1,3) on d/e - 10 on a/h; EG = 4(r-1)^2 - 5 on a/h.
- N: MG 5(M-5) - 3(cd f + cd r); EG 4(M-5) - 2(cd f + cd r).
- B: MG 4c + 6 if on a long diagonal (f==r or f+r==7); EG 3c.
- R: MG 20 on rel. 7th + 4(1 - cd f); EG 10 on rel. 7th.
- Q: MG c; EG 3c.
- K: MG shelter[cd f] - 20r with shelter = {-15, 0, 15, 10} (d/e, c/f, b/g, a/h); EG -10(cd f + cd r).
Bishop pair (bishops on both colours): +30 MG / +50 EG. Tempo: +10 MG / 0 EG, for side to move.
Mop-up: defender bare king, attacker has Q or R, or B+N, or bishops on both colours. Both kings' PSTs dropped,
add untapered 20*(cd f + cd r)(loser K) + 8*(14 - manhattan(kings)); if attacker's pieces are exactly B+N add
40*(7 - manhattan(loser K, nearer corner of the bishop's colour)).
Drawish scale: side the score favours has no pawns and its EG non-pawn material exceeds the other's by <= 310 -> /4.
Order: White-relative mg/eg -> taper (trunc toward zero) -> mop-up -> scale -> stm sign -> + 10*phase/24.

Test FENs (all 39 accepted by SF `d` with no checkers and by Stone `go perft 1`): symmetric start w/b, Italian 4N
`r1bqk2r/pppp1ppp/2n2n2/2b1p3/2B1P3/2N2N2/PPPP1PPP/R1BQK2R w KQkq - 6 5` (=10), pawn ending
`4k3/pp3ppp/8/8/8/8/PP3PPP/4K3 w - - 0 1` (=0), rook ending `3r2k1/5ppp/8/8/8/8/5PPP/3R2K1 b - - 0 1` (=1);
flips incl. Kiwipete (65), ep `...3pPp2... f6` (12), KRK `7k/8/5K2/8/8/8/8/1R6 w` (715), KBNK
`7k/8/8/8/8/8/8/2B1KN2 w` (1014) vs wrong corner `k7/...` (726), KRvKB `4k3/8/8/2b5/8/8/8/R3K3 w` (50) vs +P (305).

Flagged to Angela: flip pairs are EQUAL from the side to move's view (negatives only White-relative); integer
division must truncate toward zero (not >>); qsearch must apply the insufficient-material rule; KNNK is a known gap.
Estimates: whole eval vs material-only +150..250; pair +5..15; tempo 0..10; scale 0..10 (low confidence).

**Why:** values are frozen until Phase 5, so any weakness seen in Phase 2-4 games may trace back here.
**How to apply:** if KRK/KQK/KBNK conversion fails or games show a pattern (early queen, h-pawn pushes, passive
king), check these terms first. Related: [[phase2-design-judgments]], [[draw-test-positions]].
