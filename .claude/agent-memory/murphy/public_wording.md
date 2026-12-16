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
- Phase bands are targets, not forecasts.
- A Lichess rating always says "Lichess", in the card's title or the label. Show no number while it is provisional: the first ones read 2500-3000.

**Originality**
- "Self-made", not "fully self-made": the trainer, the openings, the test tools and the review engine are not ours.
- Labelling data with our own engine is normal practice among top engines. Say "its own", never "unique".
- No "first" or "strongest Go engine" without a dated list, and say "on one CPU".
- A test tool, a refactor or a build setting doesn't add strength. Don't list it under "each change passed SPRT".

**Live board**
- Lichess delays the public stream by 3 half-moves, an odd number, so the side to move on the page is the opposite of the live one. Never highlight a running clock. The owner chose not to mention the delay: don't raise it again.
- Take the result from `winner`, never from `status`. Don't filter idle games by result.

**Downloads:** say there is no board of its own (a double-click shows a blank console), and that a load failure usually means no AVX2.

**Profile:** a Lichess bio holds 400 characters, and each line break may count as 2.

Related: [[gauntlet-anchors]].
