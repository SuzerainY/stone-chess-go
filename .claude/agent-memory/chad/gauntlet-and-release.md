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
- Check every move is legal, not just well formed, and promotions from both colours. One engine sent uppercase letters as White only and lost 45 of 125 games to it. Another played illegal moves when searched before `ucinewgame`, and passed a format-only check.
- Probe its clock with less time left than the increment. Some spend all but 80 ms.
- A clean 28-game trial only shows a fault rate below about 10% a game; a block allows about 1%. Read its lowest clocks too.
- To end a match by hand, stop its whole process tree, then look for engines left over: some spin when their input closes.

**CCRL ratings (checked 2026-12-17)**
- Engines are tested in one burst after release and never replayed. Their ratings held within ±3 except at two list-wide method changes (2023, and `mm 1 1` in 2024-01, 40-120 lower below 2500). Age showed no effect in our gauntlets.
- Per-engine game archives `404/games-by-engine/*.7z` open with Windows `tar.exe` and give test dates.

**Blocks**
- A routine block takes 101-114 minutes; an exit block (200 pairs) 2.6-3.4 hours.
- The block's sampler flags Python too: while a block plays, parse with awk, not Python.
- The engine list's hash is in every block's identity, so a changed list is refused. Valid blocks can move to a new run directory: prove the header, Stone's row and the anchors' rows are byte-identical, copy the blocks and `build/stone-*.pgo` with its `.pgo.txt`, and change only `engines-sha256`. The script then rebuilds an identical Stone.
- The stop file is left in place on purpose: removing it could leave a sampler running.

**Comparing two gauntlets**
- Runs with the same seed, book and size play the same openings, so they can be paired by round; check the openings match. Compare only over shared anchors.
- `paired.py` (v0.3.0 release folder, out/analysis) does it; `--shared-rounds` pairs a 200-pair run with a 125-pair one. Given one run twice, it must reproduce the tool's own figure.
- Anchor spread: `spread.py` beside it. chi2 of the residuals over games + anchor error, k-1 df; widen the ± by sqrt(chi2/df). Reproduces 891a5ee's 3% and ± 36. Chain steps with `chained.py`.

**Release gate**
- `check-release.sh` can be rehearsed against a local annotated tag. Also try one with a wrong bench, to see it fail.
- v0.1.0 has no Hash option, so fastchess warns before each game. That is harmless.
- **Conversion test after a change to mate scores:** all 100 KRK and KQK games of `evidence.sh conversion` must end in mate. Its own pass mark is 98%, so count them. Games over 16 moves (KRK) or 10 (KQK) are information only, because v0.1.0 had two.
- Windows shows no SmartScreen prompt when a GUI starts the unsigned exe, only on a double-click. Smart App Control, where it is on, blocks it with no override until releases are signed.
