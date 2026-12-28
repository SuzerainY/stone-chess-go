# Position types

Stone's training tools name the type of a chess position from its board alone: the pieces and the side to move. A position can carry several types at once. This document is the list, each type's rule, and its versions. The tagger in `internal/training/positiontags` follows these words, and a test checks that this list and the tagger's table name the same types with the same bits.

The types describe positions. They don't choose or weight training data: doing that is a training change and needs an SPRT.

## Citing a figure

A figure about types names the list version and its fingerprint, the data set, and the sample, in this form:

`position types <version> <first 12 characters of its fingerprint>, data <games> <header hash>, <sample, such as every 977th position>`

Figures from different list versions, or from different data, never share a table unless they are recomputed under one version on one data set.

## Conventions

- **Phase:** knight and bishop count 1, rook 2, queen 4; the total is capped at 24.
- **Material:** pawn 1, knight 3, bishop 3, rook 5, queen 9. The material difference is the absolute difference of the two sides' totals.
- **Men:** every unit on the board, kings and pawns included.
- **Relative rank:** counted from the side's own back rank.
- **Colour:** every rule checks both colours. Only the last two types depend on the side to move, and a colour flip flips that too.
- **Hidden state:** no rule reads castling rights, the en passant square, the clocks or the history. The legal moves that few-moves and safe-checks count are those of the board with castling rights and the en passant square cleared.
- **In check:** a position is tagged only when the side to move is not in check.
- **Middlegame:** in a meaning, "middlegame" covers the stages phase-late-middlegame and phase-middlegame.
- **Pieces:** queens, rooks, bishops and knights, valued as in Material.

## Families

- **Exactly one** tag of each of these: phase (0 `phase-pawn-ending`, 1-8 `phase-endgame`, 9-16 `phase-late-middlegame`, 17-24 `phase-middlegame`); men (`men-2-5`, `men-6-7`, `men-8-plus`); material (`material-level` under 2, `material-edge-2`, `material-edge-3plus`).
- **At most one** tag of each of these: the imbalances (`imb-…`), and the endings (`rook-ending`, `minor-ending`, `queen-ending`, `rook-and-minor-ending`).
- **Context:** phase, men, material and `queens-off`. A position with no other type is untagged.

## Types

### 0. phase-pawn-ending

Only kings and pawns.

- **Rule:** Phase 0.
- **Family:** phase (context, exactly one).
- **Checked:** by code alone.

### 1. phase-endgame

An endgame with a few pieces left.

- **Rule:** Phase 1-8.
- **Family:** phase (context, exactly one).
- **Checked:** by code alone.

### 2. phase-late-middlegame

A thinned-out middlegame: queens traded, or several pieces gone.

- **Rule:** Phase 9-16.
- **Family:** phase (context, exactly one).
- **Checked:** by code alone.

### 3. phase-middlegame

Queens on and most pieces still on the board.

- **Rule:** Phase 17-24.
- **Family:** phase (context, exactly one).
- **Checked:** by code alone.

### 4. men-2-5

Five or fewer units on the board, kings included: the range where the endgame is fully solved.

- **Rule:** At most 5 men, kings included.
- **Family:** men (context, exactly one).
- **Checked:** by code alone.

### 5. men-6-7

Six or seven units on the board.

- **Rule:** 6 or 7 men, kings included.
- **Family:** men (context, exactly one).
- **Checked:** by code alone.

### 6. men-8-plus

Eight or more units on the board.

- **Rule:** 8 or more men, kings included.
- **Family:** men (context, exactly one).
- **Checked:** by code alone.

### 7. material-level

Material is equal, or one side is a single pawn up.

- **Rule:** The material difference is under 2.
- **Family:** material (context, exactly one).
- **Checked:** by code alone.

### 8. material-edge-2

One side is two pawns or the exchange up.

- **Rule:** The material difference is exactly 2.
- **Family:** material (context, exactly one).
- **Checked:** by code alone.

### 9. material-edge-3plus

One side is a piece or more up.

- **Rule:** The material difference is 3 or more.
- **Family:** material (context, exactly one).
- **Checked:** by code alone.

### 10. queens-off

Both queens are gone.

- **Rule:** No queens and phase 1 or more.
- **Family:** queens (context).
- **Checked:** by code alone.

### 11. edge-few-pawns

One side is ahead but has at most one pawn left to win with, the home of the famous drawn endings.

- **Rule:** The difference is 2 or more and the stronger side has at most one pawn.
- **Family:** none.
- **Checked:** by code alone.

### 12. extra-piece-ending

An endgame where one side has a whole extra piece.

- **Rule:** Phase 8 or less, no queens, and one side's knights, bishops and rooks (3, 3 and 5) outweigh the other's by 3 or more.
- **Family:** none.
- **Checked:** by code alone.

### 13. bishop-pair-edge

Only one side still has both bishops.

- **Rule:** One side has a light-squared and a dark-squared bishop; the other lacks one of the two.
- **Family:** none.
- **Checked:** by code alone.

### 14. opposite-bishops

Each side has one bishop, and they move on different colours.

- **Rule:** Exactly one bishop a side, on opposite square colours; other pieces may be present.
- **Family:** none.
- **Checked:** by code alone.

### 15. imb-queen-v-two-rooks

A queen against two rooks.

- **Rule:** Queens +1, rooks −2, minors 0, pawns −1..+1 (the same pattern as netdata's recipe).
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 16. imb-rook-v-bishop-and-knight

A rook against a bishop and a knight.

- **Rule:** Rooks +1, knights −1, bishops −1, pawns −1..+1 (the same pattern as netdata's recipe).
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 17. imb-exchange

A rook against a knight or bishop, with up to two pawns for it.

- **Rule:** Rooks +1, minors −1, queens 0, pawns −2..0. The recipe `imb-exchange-for-a-pawn` (pawns exactly −1) stays in netdata and is not a type.
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 18. imb-queen-v-three-minors

A queen against three knights and bishops.

- **Rule:** Queens +1, minors −3, pawns −1..+1 (the same pattern as netdata's recipe).
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 19. imb-piece-for-pawns

A knight or bishop against two or three pawns.

- **Rule:** For the side with the extra minor: minors +1, rooks and queens 0, pawns −2 or −3.
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 20. locked-centre

The central pawns are jammed head to head, so the centre is closed.

- **Rule:** The startkinds predicate: at least two rams on adjacent files within c-f, and at most one file with no pawns.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgement type.

### 21. open-centre

No pawns on the d- and e-files in a middlegame.

- **Rule:** No pawn of either side on the d- or e-file, and phase 9 or more.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgement type.

### 22. isolated-queen-pawn

A lone d-pawn with no friendly pawn beside it.

- **Rule:** A side has a d-pawn and no c- or e-pawn of its own, and phase 9 or more.
- **Family:** none.
- **Checked:** by code alone.

### 23. backward-pawn

A pawn left behind its neighbours that cannot safely advance, on a file the opponent can attack down.

- **Rule:** A pawn that has an own pawn on an adjacent file, but every such pawn is ahead of it; an enemy pawn attacks its stop square; and no enemy pawn stands on its file. An isolated pawn is not backward, as in our eval.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgement type.

### 24. doubled-isolated

Two pawns of one side stacked on one file, with no pawn of that side on either neighbouring file.

- **Rule:** A side has two or more pawns on one file and none on either adjacent file.
- **Family:** none.
- **Checked:** by code alone.

### 25. space-edge

In a middlegame, one side's central pawns stand deep in enemy territory, and the other side's do not.

- **Rule:** Phase 9 or more; one side has at least two pawns on files c-f on its relative 5th rank or beyond, and the other has none there.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgement type.

### 26. symmetric-pawn-files

Both sides have pawns on exactly the same files.

- **Rule:** Each file holds the same number of white and black pawns, and each side has at least 4 pawns.
- **Family:** none.
- **Checked:** by code alone.

### 27. opposite-majorities

Each side has an extra pawn on a different side of the board: a race to make a passed pawn.

- **Rule:** One side has exactly one pawn more on files a-d, and the other exactly one more on files e-h, in any phase.
- **Family:** none.
- **Checked:** by code alone.

### 28. advanced-passer

A passed pawn on the 6th or 7th rank while pieces are still on.

- **Rule:** A passed pawn on its relative 6th or 7th rank, and phase 9 or more.
- **Family:** none.
- **Checked:** by code alone.

### 29. pawn-on-seventh

A pawn one step from queening.

- **Rule:** A pawn on its relative 7th rank (always passed), any phase.
- **Family:** none.
- **Checked:** by code alone.

### 30. kings-uncastled

Neither king has castled yet: the opening is still going on.

- **Rule:** Phase 17 or more, the white king on e1 and the black king on e8. It reads no castling rights, and neither does the net.
- **Family:** none.
- **Checked:** by code alone.

### 31. kings-opposite-wings

The kings have castled on opposite sides.

- **Rule:** The startkinds predicate: each king on its first two ranks, one on files a-c and the other on f-h; no queen condition.
- **Family:** none.
- **Checked:** by code alone.

### 32. thin-shield

A castled king with almost no pawns in front of it, facing a queen and another attacker.

- **Rule:** The startkinds predicate exactly, as eval counts it: for either side, the king is on its own first two ranks, on files a-c or f-h; its zone is eval's KingZone, the 3×3 box centred on the king's square moved inward to files b-g and ranks 2-7, so it is always nine squares (a king on g1 or h1 gets the box f1-h3); at most one own pawn stands on its relative 2nd or 3rd rank on the zone's three files; and the other side has a queen and at least two of its knights, bishops, rooks and queens whose attacks touch the zone, counted as eval's king safety counts them: a bishop sees through its own queens, and a rook sees through its own rooks and queens on its own file.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgement type.

### 33. king-in-centre

A king stuck in the centre while the opponent's queen and more than half of the pieces, by value, are still on.

- **Rule:** Phase 15 or more, the other side has a queen, the king is on the d- or e-file of its first two ranks, and it is not on its start square with an own rook still in a corner.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgement type.

### 34. outpost

A knight on a strong central square that no pawn can ever chase away.

- **Rule:** A knight on files c-f and its relative rank 4-6, defended by an own pawn, with no enemy pawn on an adjacent file ahead of it.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgement type.

### 35. rook-ending

Only rooks and pawns are left.

- **Rule:** The only pieces are rooks, at least one a side.
- **Family:** ending (at most one).
- **Checked:** by code alone.

### 36. minor-ending

Only knights, bishops and pawns are left.

- **Rule:** The only pieces are knights and bishops, at least one a side.
- **Family:** ending (at most one).
- **Checked:** by code alone.

### 37. queen-ending

Only queens and pawns are left.

- **Rule:** The only pieces are queens, at least one a side.
- **Family:** ending (at most one).
- **Checked:** by code alone.

### 38. rook-and-minor-ending

Each side has a rook and a knight or bishop, in an endgame.

- **Rule:** Phase 8 or less; the only pieces are rooks, knights and bishops; each side has at least one rook and at least one minor.
- **Family:** ending (at most one).
- **Checked:** by code alone.

### 39. few-moves

The player to move has very few legal moves.

- **Rule:** The side to move has 12 legal moves or fewer.
- **Family:** none.
- **Checked:** by code alone.

### 40. safe-checks

The player to move has several checks the opponent cannot simply capture.

- **Rule:** The side to move has at least 3 legal moves that give check and land on a square the opponent does not attack after the move.
- **Family:** none.
- **Checked:** by code alone.

## Later types

These wait for static exchange evaluation in the tagger. They will take the next free bits when they are added.

- **trapped-piece:** a piece with no safe square, about to be lost. Rule: a knight, bishop, rook or queen of either side that the enemy wins by capture (SEE > 0) and that has no legal move to a square where its SEE is ≥ 0.
- **hanging-piece:** the side to move has a piece en prise. Rule: the side to move has a knight, bishop, rook or queen the opponent can capture with SEE > 0.

## Versions

The version is MAJOR.MINOR.PATCH, and versions before 1.0.0 are drafts that no paper quotes.

- **MAJOR:** an existing type's rule changes (including a phase band, a men bucket or a material threshold), a type is retired or renamed, or a type moves into or out of the context set.
- **MINOR:** types are added, and every existing type tags exactly as before.
- **PATCH:** wording or examples only. Rewording a judgement type's meaning is still a PATCH, but it needs a fresh blind check, because the meaning is what the reader judged.

The owner approves every MAJOR and MINOR change.

A retired type keeps its name and its bit, and never fires; a retired name is never reused. Each version is tagged `position-types-vX.Y.Z` after its change merges, and a released version never changes. The fingerprint hashes every type's answers over a fixed corpus, so it detects a change on those positions but doesn't prove a rule unchanged: every change to a rule is also reviewed by reading it. The corpus has two parts:

- **A walk of 100,000 positions** from the start, each move drawn from the sorted legal moves, so a change to move generation's order changes nothing.
- **Positions from our own self-play training set,** in `corpus.txt.gz` beside the tagger, which is only ever appended to: a real sample of the set, then for each type 50 members and 50 non-members drawn under a seed that names the type. Where the set holds fewer than 50 members of a type, the corpus takes them all. `training tag-corpus` draws them.

From 1.0.0, the tagger's `testdata/versions.txt` holds each released version's entry: the corpus length and hash it was hashed over, the games it was drawn from, and each type's bit, name, fingerprint, member count and whether it is context. Tests require each new version to be exactly the bump its change demands: MAJOR when a released type's fingerprint changes over its own release's lines, a released bit loses its name, or a type moves into or out of the context set, MINOR when types are only added, and PATCH otherwise. They also require every type to have at least 50 members, or all the set held, and 50 non-members in the corpus, because a type that never fires has a fingerprint no change can move.

| Version | Date | Fingerprint | Change |
|---|---|---|---|
| 0.1.0 | 2026-12-28 | 238963d3ca3f48af1dd54fca43c96f92ebdae7b812f7ac368a9e69c08d4a90c2 | The first tagger: 41 types from taxonomy draft 3, without trapped-piece and hanging-piece. |
