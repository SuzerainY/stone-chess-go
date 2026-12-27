---
name: gauntlet-and-release
description: Vetting a new anchor, moving gauntlet blocks between runs, comparing runs, and release-gate checks
metadata:
  type: project
---

**Vetting an anchor** (each anchor's own quirks are in engines.md, beside the engines)
- Drive it as fastchess does: `ucinewgame` first, then a clock. Some ignore `go depth`, `nodes`, `movetime` or `stop`, so a probe without a clock hangs.
- fastchess 1.8.3 ends the match when a check option's default is `False` instead of `false`. Lynx 1.3.0 fell to that after passing our own probe.
- `protocol-check.py`, `trials2.sh` and `trial-check.py` in `night-runs/2026-12-16-trials` do the whole vetting, the 1 s clock reserve included.
- Check every move is legal, not just well formed, and promotions from both colours. Faults seen: uppercase promotions as White only; illegal moves when searched before `ucinewgame`.
- Probe its clock with less time left than the increment. Some spend all but 80 ms. Read its clock code before downloading: most failures are visible there. Failed the 1 s rule at 75+0.6: Halogen 8 (clock/16 + inc, no reserve; flagged in self-play), Zahak 5.0 and 6.2 (keep 50 ms), Cadence 0.6.0 (keeps half, still 0.6 s), Tofiks 1.6.0.
- In source, find the hard cap: "remaining minus Move Overhead" with a default overhead of 0 keeps no reserve.
- A clean 28-game trial only shows a fault rate below about 10% a game; a block allows about 1%. Read its lowest clocks too.
- To end a match by hand, stop it by command line (shell-scripts.md), then look for engines left over: some spin when their input closes.

**Blocks**
- A routine block takes 101-114 minutes; an exit block (200 pairs) 2.6-3.4 hours.
- The block's sampler flags Python too: while a block plays, parse with awk, not Python. Even a 2 s test run counts: it put a REVIEW on v1.0.0's Halogen block.
- The engine list's hash is in every block's identity, so a changed list is refused. Valid blocks can move to a new run directory: prove the header, Stone's row and the anchors' rows are byte-identical, copy the blocks and `build/stone-*.pgo` with its `.pgo.txt`, and change only `engines-sha256`. The script then rebuilds an identical Stone.

**Comparing two gauntlets**
- Runs with the same seed, book and size play the same openings, so they can be paired by round; check the openings match. Compare only over shared anchors.
- `paired.py`, `spread.py` and `chained.py` in the v0.3.0 release folder (out/analysis) do it. Spread: chi2 of the residuals over games + anchor error, k-1 df; widen the ± by sqrt(chi2/df).

**Release gate**
- Rehearse `make release` and `check-release.sh` in a throwaway clone with its remote removed: tag there, run them, and try a wrong bench too.
- **Conversion test after a change to mate scores:** all 100 KRK and KQK games of `evidence.sh conversion` must end in mate. Its own pass mark is 98%, so count them. Games over 16 moves (KRK) or 10 (KQK) are information only, because v0.1.0 had two.
- Go stamps a build's version from the highest semver tag on its commit: once vX.Y.Z shares the rc's commit, a fresh build reports X.Y.Z, so check an rc binary's version before the release tag goes on. A later commit reports `X.Y.(Z+1)-0.<UTC time>-<hash>`.
