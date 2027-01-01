---
name: gauntlet-and-release
description: Vetting a new anchor, moving gauntlet blocks between runs, comparing runs, and release-gate checks
metadata:
  type: project
---

**Vetting an anchor** (each anchor's own quirks are in engines.md, beside the engines)
- Drive it as fastchess does: `ucinewgame` first, then a clock. Some ignore `go depth`, `nodes`, `movetime` or `stop`, so a probe without a clock hangs.
- fastchess 1.8.3 ends the match when a check option's default is `False` instead of `false`. Lynx 1.3.0 fell to that after passing our own probe.
- `gauntlet-runs/2026-12-29-v2-anchor-trials-6/` (run-all.sh: protocol check, ponder check, 28-game trial, pinned speed on a clock) is the latest full kit; judge with `handoff/anchor-trial-check/trial-check.py`.
- An engine with a fixed time margin sits exactly on it (Texel 1.12 read 1.000 s 22 times). Arasan 24.1 ships OwnBook on and flagged at 610 ms: out (2026-12-29).
- Check every move is legal, not just well formed, and promotions from both colours. Faults seen: uppercase promotions as White only; illegal moves when searched before `ucinewgame`.
- Probe its clock with less time left than the increment, and read its clock code before downloading: most failures show there. Failed the 1 s rule at 75+0.6: Halogen 8, Zahak 5.0 and 6.2, Cadence 0.6.0, Tofiks 1.6.0.
- Model the worst case from the hard cap in source, not the soft limit: "remaining minus Move Overhead" with overhead 0 keeps no reserve, and the lowest trial clock matched each hard-coded reserve (Pounce 3.0.0 keeps 30 ms and once lost by 3 ms). A cap of half the clock settles near increment plus overhead: Polaris 1.8.1 fell to 0.665 s, not my predicted 1.25 s.
- 4ku 5.1 caps a move at clock/3 and ignores the increment, so at 75 s one move can take 21 s. A protocol check's fixed 20 s wait wrongly calls that a stall.
- A clean 28-game trial only shows a fault rate below about 10% a game; a block allows about 1%. Read its lowest clocks too.
- To end a match by hand, stop it by command line (shell-scripts.md), then look for engines left over: some spin when their input closes.

**Blocks**
- A routine block takes 101-114 minutes; an exit block (200 pairs) 2.6-3.4 hours.
- The block's sampler flags Python too: while a block plays, parse with awk, not Python. Even a 2 s test run counts: it put a REVIEW on v1.0.0's Halogen block.
- Since tools/gauntlet-add-anchors, identity.txt holds Stone's row, not the list's hash, and each block its anchor's row: anchors can be added to a run. Runs made before it can't be resumed by it.

**Comparing two gauntlets**
- Runs with the same seed, book and size play the same openings, so they can be paired by round; check the openings match. Compare only over shared anchors.
- `paired.py`, `spread.py` and `chained.py` in the v0.3.0 release folder (out/analysis) do it. Spread: chi2 of the residuals over games + anchor error, k-1 df; widen the ± by sqrt(chi2/df).

**Release gate**
- Rehearse `make release` and `check-release.sh` in a throwaway clone with its remote removed: tag there, run them, and try a wrong bench too.
- **Conversion test after a change to mate scores:** all 100 KRK and KQK games of `evidence.sh conversion` must end in mate. Its own pass mark is 98%, so count them. Games over 16 moves (KRK) or 10 (KQK) are information only, because v0.1.0 had two.
- Go stamps a build's version from the highest semver tag on its commit: once vX.Y.Z shares the rc's commit, a fresh build reports X.Y.Z, so check an rc binary's version before the release tag goes on. A later commit reports `X.Y.(Z+1)-0.<UTC time>-<hash>`.
