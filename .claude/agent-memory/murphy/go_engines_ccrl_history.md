---
name: go-engines-ccrl-history
description: 2026-12-09 Wayback-verified - Go engines (Zahak, Combusken, Counter) WERE CCRL top 100 in 2021-2023; top-100 cutoff rose ~2970 -> ~3540; my "no Go engine reached top 100" was wrong
metadata:
  type: project
---

**I was wrong** (2026-12-09): I had endorsed "no Go engine has reached the top 100" from memory. The owner challenged it;
Wayback snapshots of ccrl.chessdom.com/ccrl/404/ and /4040/ disproved it.

Evidence (all-engines best-versions main pages unless noted):
- Blitz 2022-04-03: Combusken 2.0.0 8CPU #25 (3436), Zahak 9.0 8CPU #28 (3400), Counter 4.0 1CPU #67; #100 = 2972.
- Blitz 2022-11-10: Zahak 10.0 8CPU #31 (3439); 2023-03-14 #30; 2023-11-06 #43 (#100 = 3161).
- 40/15 2021-11-15: Zahak 8.0 **1CPU** #60 (3088), #100 = 2897. 2022-09-17: Zahak 10.0 4CPU #29.
- Single-CPU (computed from all-versions pages, families by first word): Blitz 2023-02-07 Zahak 10.0 #46,
  Combusken #60, Counter #75; 40/15 2023-01-09 Counter 5.0 #40, Zahak #43.
- Today (Dec 2026): Zahak 10.0 is #139 Blitz / #157 40/15 (multi-CPU), #172 / #189 on single-CPU lists.
  Strongest Go engine on CCRL now is **Counter 5.5** (CounterGo, active), 3360 Blitz 1CPU, not Zahak.

Verified on the live CCRL Blitz list dated 2026-12-05 (checked 2026-12-09):
- Zahak 10.0 3333 1CPU / 3441 8CPU; Zahak 9.0 3291 / 3392 (README's 3278/3406 are old values). Counter 5.5 3360 1CPU.
- Combusken 2.0.0 3272 1CPU / 3437 8CPU (repo archived 2023-12-29). Tofiks 1.6.0 2775. CounterGo last commit 2026-07.
- All-engines list #100 = 3542 (2972 in Apr 2022). On the MIXED list Zahak 8CPU (3441) and Combusken 8CPU (3437)
  outrank Counter 5.5, so "strongest Go engine" must say "on one CPU".

HCE ceiling (verified 2026-12-09, release notes + 2026-12-05 list, 1 CPU): "HCE tops out at 2700-2800" was FALSE.
- Counter 4.0/4.1 HCE 3152/3151 (NNUE first in 5.0, 3296). Combusken 1.4.0 HCE 3177 (2.0.0 = HCE + NN augment, 3272).
- Zahak HCE peak 6.2 at 2826 (7.0 first NNUE; 7.1 2972). Stockfish 11 HCE 3563 (SF12 3656). Ethereal 12.75 HCE 3424.
- First-net jumps over mature HCE: +93 to +146. My earlier "Ethereal HCE ~3100-3300" was low.
- Doesn't change the HCE time-box: it rests on Elo per effort and teacher-independence, not on a ceiling.

**Lesson:** "top N" is a moving target; the CCRL top-100 cutoff rose ~570 Elo in 4 years as the NNUE wave
(and new engines) filled the list. Never call a rank claim "first" without dated snapshots. Claims about other
engines need a check against current lists, not memory. **How to apply:** state the goal as fixed numbers,
and phrase any comparison with other Go engines as "on the <date> lists". Related: [[goal-top100-versioning]],
[[public-wording-judgments]].
