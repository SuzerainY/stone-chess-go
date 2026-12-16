---
name: measuring-speed
description: How noisy our speed figures are and why; read before any NPS claim or PGO profile refresh
metadata:
  type: project
---

CONTRIBUTING section 4 has the procedure. This is what it doesn't say.

**Noise between builds**
- Every fresh profile gives a different build, because call sites near the inliner's hot threshold flip. Twenty recordings of one commit gave 20 layouts; a pair differed in 22 of 116 engine functions on average.
- Builds of one commit differ in speed by an SD of 0.46% (95%: 0.27-0.77; 20 builds, 2026-12-15). Four small earlier runs gave 0.90%.
- `nps-ab.sh`'s interval covers sampling noise only, so identical code has printed a trailer (+1.13 ± 0.81%). **Make no `--fresh-pgo` claim under 3%** until the claim rule for fresh profiles lands in CONTRIBUTING.
- Merging ten recordings (`go tool pprof -proto a b ...`) gave identical code in the one pair compared. Its speed is not measured yet.

**Refreshing the committed profile**
- The profile before LMR cost about 5% when it was stale by several features.
- The refresh after RFP measured 2.37 ± 0.95% slower in one process, so the old profile stayed. The cause is unknown. Don't record again until one wins.

**Noise on the machine**
- Compare only samples interleaved in one run. The whole machine has drifted by 20% in an evening.
- Antivirus scanning uses half a core or more after new binaries appear. In the one run where it was logged, it was steady and didn't explain the noise.
- Runs shorter than about 1 s are 3 to 5 times noisier than runs of 2 s.
- Pairing two runs round by round removes drift; pairing two gauntlets by opening removes almost nothing (0-7% of the variance).

**Open question**
- Seven concurrent bench processes ran at 3.12M NPS each, against about 5.6M for one pinned process (2026-12-14). Untested causes: shared cores, memory bandwidth, turbo. Earlier concurrent figures, with a longer bench, were 4.9-5.0M. Test by pinning seven processes to separate cores.

**Transposition table**
- **Not on main:** page faults on first touch, not bandwidth, cause about 80% of the table's speed loss with seven 256 MB processes. Touching every page in `newTable` (branch `perf/tt-prefault`, a6ee74d) measured about +9% there and nothing for one process, at about 0.1 s per GB of setup. Its runs were refused as noisy under the old rule, so it has no trailer yet. CONTRIBUTING's setup-cost rule was written for it.
- Fastchess resends every option before each game, so the table is rebuilt every game, before the clock starts.
- A prefetch helps only with about 15 ns or more of work between knowing the key and probing. At bench depth the probe is about 2% of the CPU, so measure again at game depth before building it.
