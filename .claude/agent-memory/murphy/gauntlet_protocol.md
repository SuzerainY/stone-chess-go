---
name: gauntlet-protocol
description: My CCRL gauntlet protocol (2026-12-08) plus the FINAL v0.1.0 baseline (2026-12-11, 1732 +-23) - anchor rule, TC, size, fit, validity, cadence, measured games/hour and draw rates
metadata:
  type: project
---

Protocol I gave Angela on 2026-12-08 for the first gauntlet (chad builds the script). Check it against the first runs.

**CCRL facts (computerchess.org.uk/ccrl/404 + about page, talkchess p=918869, read 2026-12-08):** Blitz = 2'+1"
equivalent on an i7-4770K; machines are normalised with the **Stockfish 10 `bench`** (reference on the 4770K: 3,939,338
nodes, 2054 ms, ~1.92 Mnps). Hash the same for all engines, 128 or 256 MB. Generic book, at most 12 moves per side,
ponder off, own books off, up to 6-man EGTB. Ratings by Bayeselo; its "+-" I treat as 95% (SE = +-/1.96).

**Anchor rule:** use every approved anchor with |CCRL - current estimate| <= 350, at least 4, at least one >= 100
above and one >= 100 below. Information per game ~ p(1-p): 0.87-0.97 of maximum within 150 Elo, 0.5 at 300, 0.33 at
400, 0.2 at 500 (and extreme scores add intransitivity noise). Today (est ~1850): Rustic Alpha 2 (1720), Alpha 3
(1793), Halogen 3.0 (1991), MinimalChess 0.5 (2212). Halogen 6 and Leorik out until the estimate passes ~2100.
Alpha 1 only if the first run lands below ~1750. Phase 4 target set: MinimalChess, Halogen 6, Leorik + one ~2700+
(Zahak 5.0, 2726, needs owner approval): ask when the estimate passes ~2250.

**Conditions:** TC = 2'+1" divided by f, f = (8 loaded SF10 bench copies on the 5800X) vs 2054 ms; if SF10 isn't
approved, f ~1.6 estimated -> 75+0.6. A 15% error in f costs ~2-4 Elo: small next to the systematic error.
Concurrency 7 (physical cores minus one, as evidence.sh); not 16 (SMT jitter, flag risk). Hash 128 for every anchor
(Halogen 3.0 defaults to 1 MB), Threads 1, Stone gets Hash 128 once it has a TT. Defaults for everything else,
Stone's Move Overhead included (100 ms; not the Lichess 300). No TBs, no adjudication (Stone's conversion failures
are real Elo; note it biases us down vs CCRL's TB-adjudicated pool). Book 8moves_v3, pairs with both colours,
fixed seed, same opening sequence for every anchor.

**Size:** 200 pairs (400 games) per anchor, 1600 total -> game SE ~10 at 1850 (+-20 at 95%), anchor SE ~5, total
+-22; ~11-13 h at concurrency 7. 250/engine -> +-27 (~7-8 h); 1000/engine -> +-16 (~30 h). Systematic error
(narrow anchor pool, TC scaling, Bayeselo vs logistic scale, no TBs) is likely +-30-50, so more games stop paying.
**Changed my mind 2026-12-09 (owner asked about bot downtime):** 250/engine (1000 games, ~7-7.5 h) for the v0.1.0
baseline, routine rechecks and MINOR gates; 400 only at phase exits (Phase 4 exit claims 2300-2500 publicly).
Games-only +- at 250: ~+-20 (with draws) to +-25 (binomial); two such runs, same anchors, differ by +-29-35: resolves
the +450-650 Phase 4 jump easily, tells +100 from 0 but not +60 from +100 (the +100 trigger's real job is
re-centring). Cuts rejected: dropping an anchor (same hours unless games cut; loses a bracket), shorter TC (Stone's
no-TT scaling bias changes as Phase 4 adds TT/pruning, contaminating the very comparison), adjudication (hides
conversion). Accepted: blocks (~1.8 h each) may run in separate idle windows; concurrency 8 is a possible +14%
but I kept 7 (a flag costs the whole run).

**Fit:** solve sum_i (S_i - N_i p_i(R)) = 0, p_i = 1/(1+10^((R_i-R)/400)), draws = half. SE_games = sqrt(sum_i
M_i var(pair scores_i)) / (c sum_i N_i p_i(1-p_i)), c = ln10/400. Anchor term: w_i = N_i p_i(1-p_i)/sum, SE_anchor =
sqrt(sum (w_i sigma_i)^2). Report +-1.96*sqrt(both) and the games-only +- (for version comparisons with the same
set). Fit check amended 2026-12-09 (my own vector gave z = -3.49/-1.12/+1.95/+3.39: a smooth scale
compression, not an anomaly, so one-parameter z would cry wolf every run): headline R stays the one-parameter fit;
a diagnostic ML fit with a scale, p_i = 1/(1+10^(s(R_i-R)/400)), prints s and the residual z_i; REVIEW on residual
|z_i| > 2.5 (single-anchor anomaly) or s outside 0.67-1.5 (conditions not CCRL-like). Vector (exact, golden
search): s = 0.751484, R = 1842.65, residual z -0.64/+0.59/+0.27/-0.30; needs >= 3 distinct anchor ratings; the one-param chi2 was 28.7 on 3 df. Worked vector in my 2026-12-08 answer: pentanomial
counts give R = 1854.0, total +-18.7.

**Validity:** Stone 0 crashes, illegal moves, time losses, stalls (any = bug, whole gauntlet invalid). Anchor abnormal
ends <= floor(1% of its block) (2 of 250, 4 of 400; confirmed 2026-12-09), else rerun that block. Draws never invalidate. Never rerun because the number disappoints.

**Chad's implementation, agreed 2026-12-09:** one two-engine fastchess match ("block") per anchor, same book and fixed
`-srand` script constant -> every anchor and every future gauntlet gets the same 200 openings (a fixed opening sample
is a constant bias, which cancels between Stone versions; a fastchess upgrade may reshuffle it = re-baseline).
`-recover`; fastchess charges every fault to the faulting side, which matches my rule. Rerun replays only invalid or
missing blocks, after checking Stone commit+bench and engine SHA-256s. My amendment: a Stone fault whose cause is
proved external (machine not idle, OS stall) and Stone unchanged -> replay only that block; else fix and rerun all.
Every Stone fault is read in the PGN/log before any verdict. Any abnormal end involving Stone counts as a Stone fault even if
fastchess scores it a draw (block invalid); the log decides whether it was the anchor's (then it counts toward the
anchor's 4) or external. Ruled 2026-12-09 against the literal reading (every abnormal end needs a
faults.tsv row): an abnormal end fastchess charged to the anchor (Stone scored the win) stays the anchor's
automatically, printed with log lines and a REVIEW line; only Stone-loss or draw ends need a written cause. Why: manual
rows for anchor flags teach rubber-stamping; the one way Stone could cause anchor flags (CPU theft, e.g. a search
still running after bestmove) shows as a cluster that the 4-per-block cap and REVIEW lines catch. Rustic Alpha 2 approved: 1720 +-20 (952 games).
CCRL confirmed +- are Bayeselo 95%.

**PR 5 review (e42af54, 2026-12-09), my calls:** stone-fault state matches my rule. Idle check: add anchor binary
names and Go compile/link; a snapshot at block end is weak, so sample every ~60 s; another engine or fastchess in
any sample = block invalid (mechanical, decided without the number); Python/Go/lint = recorded + REVIEW line.
Enforce Threads=1 (refuse Threads != 1; require it where advertised); require Stone Hash=128 once Stone has Hash.
Seed 2700 fixed: yes (routine set = first 125 of the exit 200). Text fixes: anchor rule as a fill rule (today only 3
within 350; MinimalChess at +362 is the 4th), 75+0.6 is an ESTIMATED f=1.6 unless SF10 measured, gate size `exit`
when a release closes a phase, PATCH gauntlet inconsistency between sections 4 and 7, +100 trigger in nElo. All applied (5b31a59); seed
subset confirmed with fastchess 1.8.3. Follow-up B (60 s sampling, full-path match, engines = invalid, tools = REVIEW,
no samples = invalid) agreed; land it before the baseline starts, or pre-B blocks get invalidated mid-run.

**Follow-up B review (ed65c28, 2026-12-09): changes required.** Blocker I proved on this machine: Git Bash `ps -W`
lists a native exe launched FROM bash in POSIX form WITHOUT `.exe` (`/c/.../fastchess`), while children of fastchess
(Stone, anchors) show Windows form with `.exe`. The own-fastchess skip compared `fastchess` to `fastchess.exe` -> every
sample "engines: fastchess" -> every block invalid. Test fakes used a `.exe`-less fastchess, so they missed it. Also
required: a sample-gap check (consecutive start/sample/end times > ~180 s apart = invalid; catches a dead sampler and
Windows sleep). Suggested, not blocking: any process under the anchors' parent folder (the gauntlet folder) = engines (only
this run's anchors were matched); add cutechess-cli/c-chess-cli; own anchor left at the end check gets its own message;
stop lichess-bot before blocks. 60 s interval judged enough: anything running >= ~61 s is always caught; shorter
bursts cost < 1 core-minute, far below the +-20-25 games SE. Tools stay REVIEW (gopls's `go` bursts would otherwise
invalidate blocks). Verify after the first real block: zero "engines" samples and ~130 samples per 2.2 h block.
Re-review 7cfd59f (same day): APPROVED. All fixes in (cygpath -m both sides, gap 180 s, anchor folder, own-anchor
class). Checked: real ps -W pipeline loses no lines; `cygpath -f -` aborts at the first EMPTY line (blank lines are
dropped first, so fine). Remaining fail-open, follow-up only: an empty process list (ps/cygpath failure) reads "idle";
a too-broad anchor folder (e.g. the home dir) fails safe (everything flagged).

**Cadence:** baseline now (Phase 3 exit, v0.1.0 binary), every MINOR release gate, Phase 4 exit, and inside Phase 4
whenever the sum of passed SPRT Elo since the last gauntlet reaches ~+100 (self-play SPRT gains overstate gains vs
other engines) or a month passes; also after any change of hardware, OS, fastchess or anchor set.

**Baseline scheduling call (2026-12-10):** baseline blocks first, on pre-PGO main (the Phase 3 exit state; PGO's
SPRT gain then counts toward the +100). Speed-only changes still enter the +100 sum. Split across nights is fine if the
SAME exe file is reused (a rebuild with another Go toolchain/profile can shift NPS with identical commit+bench), no
fastchess/OS/power-plan change between nights. Mixing Stones across blocks is the only real invalidity.
Block order (most informative first, est ~1870): halogen-3-0, rustic-alpha-3-0-0 (bracket pair), minimalchess-0-5,
rustic-alpha-2 (near-redundant with Alpha 3). Baseline completes before the PGO SPRT, which gets its own night.

**Baseline 0400a26 result (2026-12-10), my reading:** H3.0 19.2% (-> 1741), A3 43.8% (-> 1750), A2 49.6% (-> 1717);
my rough one-param fit ~1735, games-only +-~27, residuals |z| <= 1: consistent. 1870 guess (Lichess-derived) was
~130 high; my older 1600-1900 range held. MinimalChess block INVALID: all 45 faults are WHITE queen promotions
sent uppercase (a7a8Q...); its Black promotions are lowercase (c2c1q) and pass, so the bug is colour-dependent.
Stone's real wins there: 5 of 205 non-forfeit games (~7.8%, -> ~1780): no contradiction, never use it.
MC's 2212 itself proves CCRL's GUI accepted uppercase -> a lowercase shim reproduces CCRL conditions. My call:
at est ~1740 the rule picks A1 (1550, engines.md), A2, A3, H3.0 (MC +472 drops out; A1 is the only 100+ below);
ask owner to approve A1 as an anchor; NEW full run with the same exe (doubles as first block-repeat noise check on
A2/A3/H3). Shim: build and verify before MC re-enters (est ~1860+). Flag: 3 of 4 anchors are Rustic (correlated
style); want a non-Rustic 1450-1650 anchor later. Phase 4 exit 2300-2500 now needs +560-760 vs my +450-650.

**Owner call 2026-12-10:** no A1, no full rerun; keep H3.0/A3/A2 blocks + ONE non-Rustic anchor 100+ below (one block).
My pick: Blunder 4.0.0 64-bit 1615 +-22 (748 g; MIT, Go, no TT, t/40+inc/2 never flags, stop/movetime unimplemented).
2nd Odonata 0.3.12 1516 +-22 (AGPL, Hash opt) but t/20+FULL inc uncapped -> flag horizon ~90+ own moves at 75+0.6.
Rejected: Shallow Blue 2.0.0 1579 (unbounded unordered_map TT, t/20+full inc), Pulse 1.7.2 1508 (edition unknown on
CCRL; C++ unsigned wrap when 0.95t<1000 ms -> think forever), TSCP 1608 (xboard, not OSI), Celestial (no licence/bin).
Approved chad's optionless-anchor rule (2026-12-10): advertised Hash/Threads forced 128/1; neither -> no options, but
engines.md must state the source-verified reason (no TT / single thread); never applies to Stone. How to find bands: CCRL `cgi/compare_engines.cgi?family=<Name>&print=Rating+list`; the full list page truncates.

**Baseline FINAL (2026-12-11, run baseline-0400a26-b, A2/A3/H3.0/Blunder 4.0.0): 1732.3 +-22.9 (games-only
+-20.7), s = 0.936; I APPROVED it as the v0.1.0 baseline.** Block perfs 1717/1750/1741/1724, z^2 sum ~1.7 on 3 df.
Blunder (non-Rustic) landed 1724 vs the 3-Rustic-ish fit ~1735: no visible style bias. Anchor SE came out ~5 (as
predicted). Recorded as my note asked: f still UNMEASURED (SF10 never run; 75+0.6 = estimated 1.6). Games/hour at
conc. 7: 131 (H3) / 133 (A3) / 134 (A2) / 140 (Blunder, spends less time); 1000 games = 7.4 h (I predicted 7-7.5).
Game draw rates: A2 20.0%, A3 18.8%, H3 12.0%, Blunder 13.6%, all 16.1%. Guesses: 1850 (protocol) and 1870
(Lichess-derived) were 120-140 HIGH; Lichess-to-CCRL mapping overrates Stone; Phase 2 band 1600-1900 held; my
3-block ~1735 was right. Every block: Stone min clock 0.45-0.48 s, 12-16 games/block under 3 s, max move 6.57 s, mean
depth 7.6-7.8 (anchors: Blunder 6.9, A2 9.7, A3 10.6, H3 14.8). Blown wins (Stone >= +3 then L or D) 7/8/8/15 per
block. Blunder block games: g3 29.gxf3? -> Qh4-g3+/Qxh3+ Rd2 mate (king safety, depth 7); g87 two queens vs Q+N,
king walked Kh6-g5-h4 into Ng2+/Nf4+ perpetual; g94 Stone KQ vs KR (no pawns, 77...Qxh4 to 127) drawn by 50-move
rule (no TB, conversion bias vs CCRL). Night 2026-12-10: MsMpEng (Defender) ran ~15% of a core all through the
Blunder block but ~1.4% in the SPRT after it, plus a ~1.2-core spike in the block's first 4 min (fresh worktrees);
the sampler does not see it; impact < 1 Elo, no invalidity. Baseline exe = main 0400a26 (v0.1.0 search/eval +
castling refactor #80, same bench), NOT the released v0.1.0 binary: say "v0.1.0's engine".
Phase 4 now needs +570-770 for 2300-2500; my realistic band ~2150-2400 (estimate): advised keep the band, add the
needed-gain sentence, revisit at the first Phase 4 gauntlet.

**Why:** the baseline every Phase 4 change is judged against. **How to apply:** after the first run, record the
measured f, real games/hour, the draw rate per anchor and how far my 1850 guess was off; adjust the size table.
Related: [[conversion-and-gauntlet]], [[rated-day1-check]].

**Post-TT gauntlet rulings (2026-12-11, for Sun 2026-12-13):** Chad's fresh-profile-in-gauntlet.sh = "what ships"
only if the profile-noise item passes (fresh builds within 0.5% NPS); else back to the make-pgo build PR. Anchors
pinned (Angela kept Blunder: protocol reads "current estimate" = measured 1732): A2, A3, Blunder 4.0.0, H3.0, H6;
1,250 games ~9.5 h; I did not object. MinimalChess dropped by owner 2026-12-10 (illegal upper-case promotions). Pool gap 2000-2400:
source an approved ~2150-2300 anchor before the next gauntlet. My centre ~1950-2050 (self-play TT gain overstates).
