---
name: measuring-speed
description: How noisy our speed figures are and why; read before any NPS claim or PGO profile refresh
metadata:
  type: project
---

**Noise between builds**
- Every fresh profile gives a different build: call sites near the hot threshold flip (20 recordings, 20 layouts). Builds of one commit differ in speed by an SD of 0.25-0.46% between sessions (2026-12-15); plan with the larger.
- `nps-ab.sh`'s interval covers sampling noise only, so identical code has printed a trailer (+1.13 ± 0.81%).
- Merging or lengthening recordings doesn't settle the build (two merged twenties still differ in 9 functions): the hot list ends at calls seen once, and some always sit near that line. Average several builds.

**Refreshing the committed profile:** one stale by several features cost about 5%; a refresh can also measure slower (2.4% after RFP, cause unknown), so measure before committing it.

**nps-ab needs equal bench counts** (measure the code-only commit beneath a weight change) **and no lichess-bot process**: ask Angela to stop the bot first.

**Noise on the machine**
- Compare only samples interleaved in one run. The whole machine has drifted by 20% in an evening.
- Runs under 1 s are 3-5x noisier than 2 s runs. Seven A/B microbench runs while the website session worked spread 30% within an arm: write "not resolved", never "no change" (Angela, 2026-12-30).
- Pairing two runs round by round removes drift; pairing two gauntlets by opening removes almost nothing (0-7% of the variance).

**Transposition table:** first-touch page faults are about 80% of its loss with seven 256 MB processes (prefaulting gave +9% there, 0 for one process); child-bucket prefetch was within noise. Four builds a side resolve only 1.5-2%.

**Gates on time to depth (2026-12-16)**
- Count each pair of builds as one result. Over runs, futility's interval was ±0.4%; over its four build pairs it was ±1.9%. Eight pairs on an idle machine gave about 1%. Dry-run a gate's scripts on main only, or the run shows you figures early.
- Use a geometric mean over many game positions, not a total. At depth 15, 5 of 100 positions held 43% of the nodes, and for SEE pruning at depth 8 the total fell 17% but the geometric mean 9%.
- Fix the statistic, the sample and what voids a run before timing. A near miss otherwise invites a choice.
- An STC beside the bot can refuse before any game: each side's fresh PGO recording waits up to 600 s for under 0.5 busy cores. Desktop apps and one Firefox tab have caused it (2026-12-20). Check the whole machine's load just before starting.
