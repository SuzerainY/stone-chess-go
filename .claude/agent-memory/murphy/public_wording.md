---
name: public-wording
description: Claims an engine developer would challenge; read before reviewing the website, release notes, README or the bot's profile
metadata:
  type: feedback
---

Engine developers and titled players check these claims.

**Strength**
- Write "kept only if it passes SPRT", never "proven". Don't say a change must "beat" main: a non-regression test shows only "not worse".
- Stone has no CCRL rating: write "estimated CCRL Blitz", with the ± explained above its first use. The goal is pinned, not estimated. Never imply CCRL has listed or will list Stone.
- Name the lists, "CCRL Blitz and 40/15". Plain "CCRL" also covers lists that aren't our goal.
- Round in headlines ("about 2150"); give the exact figure once, beside its conditions.
- Don't publish the Elo of an SPRT that stopped early as the size of a gain. Use the paired gauntlet difference.
- Phase bands: the roadmap's column says "Expected", so a band must hold my forecast centre near its middle. I once set v1.0.0 at 2750-2850 with my centre (2750) at its floor; the engine-session Murphy caught it (2026-12-20). Its low end must also clear the latest estimate's ±, or it reads as already met: take that to the owner, don't patch it with a clause.
- When the anchors disagree beyond the ±, the wider figure goes beside the result on the site too.
- "Draw scaling" means near the 50-move rule only: known draws get no rule, so never "draw scaling for known draws".
- A Lichess rating always says "Lichess", in the card's title or the label. Show no number while it is provisional: the first ones read 2500-3000.

**Originality**
- "Self-made", not "fully self-made": the trainer, the openings, the test tools and the review engine are not ours.
- /play's first moves come from a Stockfish-vetted table. The owner chose not to name Stockfish on /play (2026-12-21): don't raise it again. Never claim Stone picks those moves alone, or call the site "fully self-made".
- Labelling data with our own engine is normal practice among top engines. Say "its own", never "unique".
- No "first" or "strongest Go engine" without a dated list, and say "on one CPU".
- A test tool, a refactor or a build setting doesn't add strength. Don't list it under "each change passed SPRT".

**Live board**
- Lichess delays the public stream by 3 half-moves, an odd number, so the side to move on the page is the opposite of the live one. Never highlight a running clock. The owner chose not to mention the delay: don't raise it again.
- Take the result from `winner`, never from `status`. Don't filter idle games by result.

**/play lags releases:** its "same moves as the downloadable engine" line turns false whenever a release ships before /play moves to it. Check it at every release.

**Downloads:** say there is no board of its own (a double-click shows a blank console), and that a load failure usually means no AVX2.

**Profile:** a Lichess bio holds 400 characters, and each line break may count as 2.

**Named engines:** never claim on the site that Stone passes a named engine by setting our estimate beside its CCRL rating; head-to-head results against an anchor read high when that anchor can't convert endings.

Related: [[gauntlet-anchors]].
