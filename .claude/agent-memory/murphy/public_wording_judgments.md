---
name: public-wording-judgments
description: My calls on public website wording (stone-chess-web, 2026-12-07) - SPRT "passes" not "proves", "estimated CCRL", no band on the current phase, the checkable world-title bio line
metadata:
  type: project
---

Calls for the public site (stone-chess-web), roadmap and bios, 2026-12-07:
- SPRT accepts or rejects at set error rates: write "kept only if it passes SPRT", never "proven by"/"prove itself".
- Stone has no CCRL rating, only estimates from our gauntlet against CCRL-rated engines: write "estimated CCRL
  Blitz". A bare "CCRL 2900" on a page makes engine developers wince.
- Bands for Phases 4-6 are exit criteria, so they belong on the page as targets. The Phase 2 band is a guess that
  is never an exit criterion, and it sits beside a live Lichess rating on another scale: advised dropping it until
  the first gauntlet (Phase 3) gives a measured number.
- "The rest of a modern search" overclaims Phase 4: singular extensions, correction histories and Lazy SMP are Phase 6.
- Bio: a specific world rapid+blitz title record is checkable and every titled player knows the real list. The owner
  chose plain backstories (AI-agent badge on cards); I gave a version that keeps it and a less checkable alternative.
- Phase 2 shown done while only v0.1.0-rc.1 exists: the summary must not say a v0.1.0 exists. Advised "The first
  release, v0.1.0, follows as Phase 3's first step." and, once tagged, "Released as v0.1.0." Flagged that the roadmap's
  Phase 2 exit criterion (v0.1.0 tagged) contradicts Phase 3 step 1; check whether the roadmap was reconciled.

- Download button (v0.1.0): advised "Download the engine", En Croissant + Cute Chess as GUI examples (Arena is
  Windows-only and dated, wrong pairing with a Linux build), plain-words AVX2 ("most Intel/AMD PCs of the last ten
  years"), "no Mac build yet", and a strength caveat that points to the live Lichess rating instead of a number.
- "How to run it" bullets (replaced the helper paragraph): say "no board of its own" so users don't double-click the
  exe (blank console looks broken); name AVX2 as the likely cause when the engine won't load (GUIs may not show the
  error); a GUI-launched exe likely skips SmartScreen, so the first warning is probably the browser download one, and
  Smart App Control blocks with no override. Left exact Windows wording to Chad.

- Hero live Lichess stats + live board (planned 2026-12-07): hide the rating number while the API says prov (2373 at
  RD 392 after 2 rated games sat next to the goal number); show only blitz/rapid with games > 0; prefix every rating
  "Lichess"; no W/D/L in the hero; board from Stone's side; result from `winner`, never from `status` alone.
  I wrongly flagged 23/25 casual games as a config problem: rated matchmaking had already merged (PR #43); check git
  log before judging bot config from API counts. Chad found the anon game stream delays 3 plies (clocks static,
  whole seconds); I accepted static clocks, "half-moves" not "moves" in the label, no chessops, idle = fixed area.
- Live-board review (2026-12-08, branch feat/live-lichess): changed my earlier OK of "2493?" on the bot's own player
  row: Stone's provisional per-game ratings ran 3001?/2623?/2493? in its first rated games, so a "3001?" beside a goal
  number is the misreading the tiles avoid. Bot row: no number while provisional; opponents keep "1727?".
  Real game ios3RyxX screenshot showed a white rook gliding c6->a8 over b7 (a multi-ply jump at game end animated as
  one move): animate only single-ply steps. Asked for coordinates on (flipped board + square-named aria-label), no
  "½–½" for unknownFinish, "is playing" not "started" in the join-mid-game announcement.

- Lichess bot bio (2026-12-08): lila UserForm caps bio at 400 chars and 10 \p{So}/emoji symbols (checked in source).
  Browser textareas may send CRLF, so budget 2 chars per line break. My bio: no Elo, the challenge window written as
  "3-15 min + 0-10 s increment" (config min_base 180..max_base 900 is all blitz/rapid), "1 thread" (Stone's only UCI
  option is Move Overhead), "not 24/7" instead of a schedule, optional "Run by: @" line left for the owner.

- Goal-change copy (2026-12-09, top-100 goal): the target is pinned, not "estimated" (only Stone's own numbers are
  estimates); no human-equivalent line in copy (retired 2026-12-09, [[goal-top100-versioning]]); never imply a CCRL listing (testers choose);
  tagline names "CCRL Blitz and 40/15" (bare "CCRL lists" includes FRC/324, which are not goals); site Phase 5 had
  said labels come from "Lichess's published evaluations", wrong since #63. Phase 3: exit met by the letter, but no
  baseline gauntlet had run and the gauntlet-sampling branch was unmerged: advised keeping it "In progress" until
  v0.1.0's estimate is published. Check whether Angela/owner kept that.

- Phase 3 done / Phase 4 current copy (2026-12-11, first estimate 1732 +-23): engine code v0.1.0..0400a26 differs only
  by the castling refactor (#80), so "puts v0.1.0 at" is honest; Phase 3 detail says "v0.1.0's engine" to match the
  roadmap. Don't publish the +41 PGO SPRT figure (early-stop artefact) or my +-30-50 systematic guess; say "more nodes
  per second" not bare "faster"; write "75 s + 0.6 s" (site uses minutes elsewhere). "Each target is a phase's exit
  criterion" is false for the v1.0.0 band and "passing 3000" -> "ratings each phase sets out to reach, not forecasts";
  "Targets are estimated ratings" reads as "targets are estimates": fixed in the same change. "Ready for Chess960"
  overclaims (needs FEN/UCI_Chess960/perft, Phase 5). A "Done so far" list after "Each change is kept only if it passes
  SPRT" implies the castling refactor passed one -> "Each change to its play". Check what the owner kept.

**Why:** public text is read by engine developers and titled players who check claims.
**How to apply:** reuse these rules for README, release notes and any later site copy; see whether the owner kept the
title line and whether anyone objected. Related: [[review-process-judgments]].

**About section reframe (2026-12-09):** The owner wants About = one goal line + what makes Stone special; ratings live in the roadmap section. My calls: never say a change must "beat" main (non-regression SPRTs only show "not worse") -> "passing SPRT"; "no Go engine has reached" - I called it true; WRONG, Go engines were CCRL top 100 in 2021-23 (see [[go-engines-ccrl-history]]); Stone-only labels is standard practice in top engines (Stormphrax etc.), so present it as "its own", never as unique; "every decision in the roadmap" overstated (decisions also live in CONTRIBUTING, AGENTS.md, PRs) -> "plan public"; "not on CCRL / estimates" caveat belongs where numbers are, i.e. roadmap section, not About.
