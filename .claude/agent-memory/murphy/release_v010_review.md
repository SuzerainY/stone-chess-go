---
name: release-v010-review
description: v0.1.0-rc.1 (7105005, bench 13333455) stress-test review 2026-12-07 - normal draw/colour stats, one no-progress 50-move draw in a won R+3P v R ending (FEN)
metadata:
  type: project
---

Stress run: 500 self-play games at 10+0 on 8moves_v3: 213-173-114 (White 54%), draws 81 threefold,
15 insufficient material, 13 fifty-move, 5 stalemate. These are normal baselines for comparing later releases.

- Stalemates: 4 KPK endings already theoretically drawn, 1 rook sacrifice into stalemate (draw anyway). Not a bug.
- **Real weakness, fastchess game 235:** R+3P v R, SF -10.96, drawn by 50-move rule. Black (Stone) evaluated
  ~+4.1 throughout and shuffled its king for 50 moves without pushing a pawn. Last irreversible position
  `8/6k1/7r/5p2/5p2/3K3p/7R/8 w - - 0 70`. Same no-progress pattern as [[first-search-evidence-review]].
- Release notes: I recommended no rating figure for v0.1.0 at release (untested Elo claims are against CONTRIBUTING).
  CHANGELOG.md was dropped 2026-12-11 (notes go in the tag); v0.1.0's strength now lives in the roadmap's "Release
  strength" table, measured after the fact (1732 +-23, on main 0400a26, same bench) - I asked that the row say so.

**Why:** baseline for later release stress runs, plus a conversion test position. **How to apply:** use the FEN
in a no-progress/50-move conversion test when Phase 4/5 adds halfmove-clock scaling or passed-pawn terms.
