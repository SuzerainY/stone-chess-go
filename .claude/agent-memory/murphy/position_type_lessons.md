---
name: position-type-lessons
description: Lessons from drafting the position-type taxonomy (2026-12-28): data shape, share estimates, blind checks, the no-peeking rule
metadata:
  type: project
---

**The training data is endgame-heavy** (v1.0.0 self-play, 50k boards): phase 1-8 46%, queens off 56%, material gap 2+ 48%, 6th/7th passer 18%, 3+ checks 19%. My share guesses for endgame tags were 3-6x too low.
**How to apply:** never quote a tag share before a boards-only sample. A tag that fires on a third or more of positions is context (like phase), not a type.

**Ordinary middlegames stay partly untagged.** Even with the five structure tags, 6.7% of all positions are middlegames with no specific tag. That is chess, not a gap to force shut. Queenless endgames were the bigger gap (7.8%): half were rook-and-minor against rook-and-minor, which earned a tag. The rest are a piece up, already told by the material family.

**What the untagged positions are** (60 boards, 2026-12-28):
- The queen-on middlegames are mostly the opening: in 12 of 25, both kings were still on e1/e8. Our net has no castling input, so this is a real blind spot to watch.
- The queenless endings are mostly a whole piece up (11 of 15).
- Reject a candidate tag that is only the crossing of existing context tags (for example, queenless middlegame = the late-middlegame band with queens off).
- A bar set before measuring is applied as set. Angela added opposite-majorities, which I had called borderline, because it passed the bar. Raise a chess objection to a rule openly; never change a rule to move its share.

**My errors, caught by Angela:**
- I called a rule "classical" when it wasn't: my backward pawn included isolated pawns. Check a definition against our eval's doc.go before claiming it.
- I counted "untagged" with one definition in the code and another in the document. Use one definition for both.

**Process lessons (Angela, accepted):**
- Search types that predict may use only the 5k search. The 20k score is the target, so it is used only in "changed", for measuring.
- I can't judge my own rules blind; a fresh reader who knows only the meanings does it. Counted tags (legal-move counts, material) need only the code check.
- Nobody looks at error or depth gain by tag until the owner approves the definitions. Tags are chosen for chess meaning, not results.
- Each round of new types gets games no earlier round used, and a net's error is measured only on games it never trained on.

**Blind-check design (Angela's rulings, 2026-12-28):**
- A meaning must state every floor of its rule in the reader's terms. Show the stage under each board.
- A piece count does not follow phase. Value does: with a queen on, phase 15 or more is at least 58% of the pieces' value, and phase 11 or less at most 48%. Count all 8 minor pieces when bounding: I first used 4 and Angela caught it.
- Reader A decides, because the frozen bar's power is for one reader. Reader B is shown beside A.
- Unmarked counted controls (opposite-bishops, doubled-isolated) separate a misread board from a wrong meaning.
- Pair overlap is the rarer type's share: read its direction before a chess sentence (I misread 63.1% vs 22.9%). Check struck rows before calling one missing.

**Blind check run 1 lessons:** readers fail a sentence that names a picture ("at home", "jammed", "left behind") wider or narrower than the rule: say the exclusion outright. The owner wants every type checkable by eye (no code-only types): test visible candidates against the readers' marks (direct ring attacks matched 20/22 vs 15/28). Before blaming a rule, check every mark isn't already explained by the sentence (Angela's recount: my f-file king case was all castle-ready e1/e8 kings).


Related: [[training-data-evidence]], [[process-rulings]].
