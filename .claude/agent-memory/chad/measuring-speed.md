---
name: measuring-speed
description: How noisy our speed figures are and why; read before any NPS claim or PGO profile refresh
metadata:
  type: project
---

CONTRIBUTING section 4 has the procedure. This is what it doesn't say.

**Noise between builds**
- Every fresh profile gives a different build, because call sites near the inliner's hot threshold flip. Twenty recordings of one commit gave 20 layouts; a pair differed in 22 of 116 engine functions on average.
- Builds of one commit (f42d685) differ in speed by an SD of 0.46% (95%: 0.27-0.77) and 0.25% (0.00-0.50) in two sessions of 20 builds, 2026-12-15; pooled 0.37%. Plan with the larger: the spread itself varies between sessions.
- `nps-ab.sh`'s interval covers sampling noise only, so identical code has printed a trailer (+1.13 ± 0.81%).
- Merging recordings, or recording longer, doesn't settle the build: two merged tens still differ in 0-18 functions, two merged twenties in 9 (single recordings: 7-55). The compiler's hot list ends at calls seen once in a 20 s recording, and some calls always sit near that line. Average several builds instead.

**Refreshing the committed profile**
- The profile before LMR cost about 5% when it was stale by several features.
- The refresh after RFP measured 2.37 ± 0.95% slower in one process, so the old profile stayed. The cause is unknown. Don't record again until one wins.

**Noise on the machine**
- Compare only samples interleaved in one run. The whole machine has drifted by 20% in an evening.
- Antivirus scanning uses half a core or more after new binaries appear. In the one run where it was logged, it was steady and didn't explain the noise.
- Runs shorter than about 1 s are 3 to 5 times noisier than runs of 2 s.
- Pairing two runs round by round removes drift; pairing two gauntlets by opening removes almost nothing (0-7% of the variance).

**Open question**
- Seven concurrent bench processes ran at 3.12M NPS each, against about 5.6M for one pinned process (2026-12-14). Untested causes: shared cores, memory bandwidth, turbo. Earlier concurrent figures, with a longer bench, were 4.9-5.0M. Seven searchers in one process with 2 MB tables ran at 4.3M each (2026-12-16). Test by pinning seven processes to separate cores.

**Transposition table**
- **Not on main:** page faults on first touch, not bandwidth, cause about 80% of the table's speed loss with seven 256 MB processes. Touching every page in `newTable` (branch `perf/tt-prefault`, a6ee74d) measured about +9% there and nothing for one process, at about 0.1 s per GB of setup. Its runs were refused as noisy under the old rule, so it has no trailer yet. CONTRIBUTING's setup-cost rule was written for it.
- Fastchess resends every option before each game, so the table is rebuilt every game, before the clock starts.
- **Prefetching the child's bucket is dropped (2026-12-16):** -0.82 ± 1.51% for one process and +1.15 ± 1.84% for seven with 256 MB, while the placement control moved further in both. Four builds a side resolve about 1.5-2%, so this test can't show a gain of 1%. Don't build one expected to be that small.

**Gates on time to depth (2026-12-16)**
- Count each pair of builds as one result. Over runs, futility's interval was ±0.4%; over its four build pairs it was ±1.9%. In a pilot with the bot on, two pairs of builds of one engine differed by 1.05% and 0.36%. The aspiration gate's eight pairs ranged from -1.7% to +1.6% on an idle machine: ±1.0% with 8 pairs. Dry-run a gate's scripts on main only, or the run shows you figures early.
- Use a geometric mean over many game positions, not a total. At depth 15, 5 of 100 positions held 43% of the nodes, and for SEE pruning at depth 8 the total fell 17% but the geometric mean 9%.
- Fix the statistic, the sample and what voids a run before timing. A near miss otherwise invites a choice.
