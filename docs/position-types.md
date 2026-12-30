# Position types

Stone's training tools name the type of a chess position from its board alone: the pieces and the side to move. A position can carry several types at once. This document is the list, each type's rule, and its versions. The tagger in `internal/positiontypes` follows these words, and a test checks that this list and the tagger's table name the same types with the same bits.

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
- **Color:** every rule checks both colors. Only the last two types depend on the side to move, and a color flip flips that too.
- **Hidden state:** no rule reads castling rights, the en passant square, the clocks or the history. The legal moves that few-moves and safe-checks count are those of the board with castling rights and the en passant square cleared.
- **In check:** a position is tagged only when the side to move is not in check.
- **Middlegame:** in a meaning, "middlegame" covers the stages phase-late-middlegame and phase-middlegame.
- **Pieces:** queens, rooks, bishops and knights, valued as in Material.
- **Blind check:** a pass shows that a careful reader of a type's sentence and the tagger agree on positions. It does not show that the rule captures the chess idea behind the name; that rests on the rule's stated reasoning and stays open to challenge.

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

Most pieces still on the board, nearly always with at least one queen.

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

The two sides' material, counted in points, is equal or differs by one.

- **Rule:** The material difference is under 2.
- **Family:** material (context, exactly one).
- **Checked:** by code alone.

### 8. material-edge-2

One side is exactly two points of material up, such as two pawns or the exchange.

- **Rule:** The material difference is exactly 2.
- **Family:** material (context, exactly one).
- **Checked:** by code alone.

### 9. material-edge-3plus

One side is three or more points of material up, such as a piece.

- **Rule:** The material difference is 3 or more.
- **Family:** material (context, exactly one).
- **Checked:** by code alone.

### 10. queens-off

No queens are on the board, but other pieces are.

- **Rule:** No queens and phase 1 or more.
- **Family:** queens (context).
- **Checked:** by code alone.

### 11. edge-few-pawns

One side is at least two points of material ahead but has at most one pawn left to win with, the home of the famous drawn endings.

- **Rule:** The difference is 2 or more and the stronger side has at most one pawn.
- **Family:** none.
- **Checked:** by code alone.

### 12. extra-piece-ending

An endgame without queens where one side has a whole extra piece.

- **Rule:** Phase 8 or less, no queens, and one side's knights, bishops and rooks (3, 3 and 5) outweigh the other's by 3 or more.
- **Family:** none.
- **Checked:** by code alone.

### 13. bishop-pair-edge

Only one side still has both bishops.

- **Rule:** One side has a light-squared and a dark-squared bishop; the other lacks one of the two.
- **Family:** none.
- **Checked:** by code alone.

### 14. opposite-bishops

Each side has one bishop, and they move on different colors.

- **Rule:** Exactly one bishop per side, on opposite square colors; other pieces may be present.
- **Family:** none.
- **Checked:** by code alone.

### 15. imb-queen-v-two-rooks

A queen against two rooks, with the pawns level or one apart.

- **Rule:** Queens +1, rooks −2, minors 0, pawns −1..+1 (the same pattern as netdata's recipe).
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 16. imb-rook-v-bishop-and-knight

A rook against a bishop and a knight, with the pawns level or one apart.

- **Rule:** Queens 0, rooks +1, knights −1, bishops −1, pawns −1..+1 (the same pattern as netdata's recipe).
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 17. imb-exchange

A rook against a knight or bishop, with up to two pawns for it.

- **Rule:** Rooks +1, minors −1, queens 0, pawns −2..0. The recipe `imb-exchange-for-a-pawn` (pawns exactly −1) stays in netdata and is not a type.
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 18. imb-queen-v-three-minors

A queen against three knights and bishops, with the pawns level or one apart.

- **Rule:** Queens +1, rooks 0, minors −3, pawns −1..+1 (the same pattern as netdata's recipe).
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 19. imb-piece-for-pawns

A knight or bishop against two or three pawns.

- **Rule:** For the side with the extra minor: minors +1, rooks and queens 0, pawns −2 or −3.
- **Family:** imbalance (at most one).
- **Checked:** by code alone.

### 20. locked-center

On at least two of the c-, d-, e- and f-files, one of them the d- or e-file, a white and a black pawn are jammed head to head. Neither the d- nor the e-file is empty, and at most one file on the board has no pawns.

- **Rule:** A ram is a white pawn with a black pawn directly in front of it. Rams stand on at least two of the files c-f, at least one of them on d or e; the d-file and the e-file each hold at least one pawn; and at most one file has no pawns. Rams are counted by file, so two on one file count once.
- **Not the Locked start:** the training starts' Locked branch kind keeps its own rule, rams on two adjacent files within c-f and at most one file with no pawns. Neither contains the other: a stonewall's rams on d and f are only this type, and rams on c and d beside an empty e-file are only the start.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgment type.

### 21. open-center

In a middlegame, there is no pawn of either side on the d- or e-file.

- **Rule:** No pawn of either side on the d- or e-file, and phase 9 or more.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgment type.

### 22. isolated-queen-pawn

In a middlegame, a d-pawn whose side has no pawn on the c- or e-file.

- **Rule:** A side has a d-pawn and no c- or e-pawn of its own, and phase 9 or more.
- **Family:** none.
- **Checked:** by code alone.

### 23. backward-pawn

A pawn on any rank with a friendly pawn on a file beside it, every such pawn having advanced past it; an enemy pawn covers the square in front of it, and no enemy pawn is on its file.

- **Rule:** A pawn that has an own pawn on an adjacent file, but every such pawn is ahead of it; an enemy pawn attacks its stop square; and no enemy pawn stands on its file. An isolated pawn is not backward, as in our eval.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgment type.

### 24. doubled-isolated

Two pawns of one side stacked on one file, with no pawn of that side on either neighboring file.

- **Rule:** A side has two or more pawns on one file and none on either adjacent file.
- **Family:** none.
- **Checked:** by code alone.

### 25. space-edge

In a middlegame, one side has at least two pawns on the c- to f-files that have crossed into the opponent's half, and the other side has none on those files that have crossed.

- **Rule:** Phase 9 or more; one side has at least two pawns on files c-f on its relative 5th rank or beyond, and the other has none there.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgment type.

### 26. symmetric-pawn-files

Each file holds as many white pawns as black ones, and each side has at least four pawns.

- **Rule:** Each file holds the same number of white and black pawns, and each side has at least 4 pawns.
- **Family:** none.
- **Checked:** by code alone.

### 27. opposite-majorities

One side has exactly one pawn more on files a-d, and the other exactly one more on files e-h.

- **Rule:** One side has exactly one pawn more on files a-d, and the other exactly one more on files e-h, in any phase.
- **Family:** none.
- **Checked:** by code alone.

### 28. advanced-passer

In a middlegame, a passed pawn on its 6th or 7th rank.

- **Rule:** A passed pawn on its relative 6th or 7th rank, and phase 9 or more.
- **Family:** none.
- **Checked:** by code alone.

### 29. pawn-on-seventh

A pawn one step from queening.

- **Rule:** A pawn on its relative 7th rank (always passed), any phase.
- **Family:** none.
- **Checked:** by code alone.

### 30. kings-uncastled

With most pieces on the board, each king is still on its back rank: on the d- or e-file, or nearer a corner with one of its own rooks on the corner side of it.

- **Rule:** Phase 17 or more, and for both sides the king is on its own first rank, and either on the d- or e-file, or on another file with an own rook on that rank on the corner side of the king (further from the center). It reads no castling rights, and neither does the net.
- **Limits:** It reads the board, not castling rights: a castled king that walks back to d1, or gets a rook to its corner side again, counts again, and a king on f1 whose h-side rook has gone does not, because it looks like a castled king.
- **Family:** none.
- **Checked:** by code alone.

### 31. kings-opposite-wings

Each king is on its first two ranks, one on files a-c and the other on f-h.

- **Rule:** Each king on its first two ranks, one on files a-c and the other on f-h; no queen condition. It is the training starts' OppositeWings predicate, and a test checks that the two agree.
- **Family:** none.
- **Checked:** by code alone.

### 32. thin-shield

A king on files a-c or f-h, on its first two ranks, with at most one of its own pawns on its 2nd or 3rd rank in the three nearest files. The opponent has a queen, and at least two of its pieces attack squares next to the king, empty or not.

- **Rule:** For either side:
  - the king is on files a-c or f-h, on its own first two ranks;
  - at most one own pawn stands on its relative 2nd or 3rd rank on the three files nearest the king: a-c for a king on a or b, f-h for one on g or h, and the king's file with both neighbors for one on c or f;
  - the other side has a queen;
  - at least two of the other side's knights, bishops, rooks and queens each attack a square next to the king, empty or held by either side. Attacks are ordinary moves: any piece in the way blocks, and there are no x-rays.
- **Not the Attacking start:** the training starts' Attacking kind keeps startkinds' ThinShield, which is eval's king-safety trigger: pieces that reach eval's 3×3 king zone, with eval's x-rays. Every position this type tags, that predicate tags too, but not the other way round.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgment type.

### 33. king-in-center

A king on the d- or e-file that can't just castle away: it has left its starting square, or neither of its rooks is still in a corner. The opponent has a queen, and both sides' pieces together are still worth more than half of what they started with: more than 31 of 62 points (queen 9, rook 5, bishop or knight 3). A king at home with a rook still in a corner does not count.

- **Rule:** The other side has a queen; the knights, bishops, rooks and queens of both sides together are worth more than 31, at 3, 3, 5 and 9; the king is on the d- or e-file; and it is not on its start square with an own rook still in a corner.
- **Not covered:** a king that walks out on the c- or f-file beyond its second rank is in no king type.
- **Limits:** It treats e1 and e8 as every king's starting square, so in Chess960 a king that starts on d1, or on e1 with no rook in a corner, counts from the first move until it castles away.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgment type.

### 34. outpost

A knight on the c- to f-files, from its side's fourth rank to its sixth, defended by one of its own pawns, with no enemy pawn ahead of it on the files beside it.

- **Rule:** A knight on files c-f and its relative rank 4-6, defended by an own pawn, with no enemy pawn on an adjacent file ahead of it.
- **Family:** none.
- **Checked:** by code, and blind-checked as a judgment type.

### 35. rook-ending

Only rooks and pawns are left, and each side has a rook.

- **Rule:** The only pieces are rooks, at least one per side.
- **Family:** ending (at most one).
- **Checked:** by code alone.

### 36. minor-ending

Only knights, bishops and pawns are left, and each side has a knight or a bishop.

- **Rule:** The only pieces are knights and bishops, at least one per side.
- **Family:** ending (at most one).
- **Checked:** by code alone.

### 37. queen-ending

Only queens and pawns are left, and each side has a queen.

- **Rule:** The only pieces are queens, at least one per side.
- **Family:** ending (at most one).
- **Checked:** by code alone.

### 38. rook-and-minor-ending

Each side has a rook and a knight or bishop, in an endgame.

- **Rule:** Phase 8 or less; the only pieces are rooks, knights and bishops; each side has at least one rook and at least one minor.
- **Family:** ending (at most one).
- **Checked:** by code alone.

### 39. few-moves

The player to move has 12 legal moves or fewer.

- **Rule:** The side to move has 12 legal moves or fewer.
- **Family:** none.
- **Checked:** by code alone.

### 40. safe-checks

The player to move has at least three checks that land on squares the opponent does not attack.

- **Rule:** The side to move has at least 3 legal moves that give check and land on a square the opponent does not attack after the move.
- **Family:** none.
- **Checked:** by code alone.

## The position-types program

`position-types` names the types of positions from the command line, with the same code as Stone's training tools:

```
position-types [-proof] [-json] < positions.txt
position-types -list
```

- It reads FENs from standard input, one a line, and answers every line in order. Text answers start with the line `position types <version> <fingerprint>`; JSON answers, one a line, carry both in each answer.
- `-proof` gives the reason for each type: every number the rule measured with the limits it had to meet, and each side's count where the rule compares the sides; the squares that made it hold, each attacker with the squares it attacks, and the facts it checked, with one part for each side or piece. The phase and material types also give the scale they count in. The reasons are recorded by the code that decides the types, so `-proof` never changes an answer.
- The castling field is ignored, because no type reads it, so Chess960 FENs are read too.
- A position whose side to move is in check is answered "not covered", with no types.
- A line that is not a FEN, a blank line included, is answered with the reason it could not be read, so there is always one answer for each input line. The lines after it are still answered; the program then exits with status 1.
- `-list` writes the list as JSON: each type's bit, name, family and whether it is context, with the version and fingerprint.
- `-answers` writes `answers.tsv`: each corpus position as a complete FEN and its types, under the version and fingerprint. Its castling, en passant and clock fields are filler. It is under CC0, and another implementation can be checked against it.

Pushing a version's tag, `position-types-vX.Y.Z`, publishes the program for Windows and Linux, `answers.tsv`, a readme and `SHA256SUMS` as a GitHub release that is never marked as the latest, which stays the engine's. The job first checks that the tag is annotated, is on main, and names the program's list version. Then it checks that each build, run on its own system, writes `answers.tsv` exactly, matching the hash a test pins, and reads every FEN in it back to the same types. The readme for these downloads is `cmd/position-types/README.md`.

It is built from `cmd/position-types`, `internal/positiontypes`, `internal/board` and `internal/chess`, and uses no evaluation or search.

## Later types

These wait for static exchange evaluation in the tagger. They will take the next free bits when they are added.

- **trapped-piece:** a piece with no safe square, about to be lost. Rule: a knight, bishop, rook or queen of either side that the enemy wins by capture (SEE > 0) and that has no legal move to a square where its SEE is ≥ 0.
- **hanging-piece:** the side to move has a piece en prise. Rule: the side to move has a knight, bishop, rook or queen the opponent can capture with SEE > 0.

## Versions

The version is MAJOR.MINOR.PATCH, and versions before 1.0.0 are drafts that no paper quotes.

- **MAJOR:** an existing type's rule changes (including a phase band, a men bucket or a material threshold), a type is retired or renamed, or a type moves into or out of the context set.
- **MINOR:** types are added, and every existing type tags exactly as before.
- **PATCH:** wording or examples only. Rewording a judgment type's meaning is still a PATCH, but it needs a fresh blind check, because the meaning is what the reader judged.

The owner approves every MAJOR and MINOR change.

A retired type keeps its name and its bit, and never fires; a retired name is never reused. Each version is tagged `position-types-vX.Y.Z` after its change merges, and a released version never changes. The fingerprint hashes every type's answers over a fixed corpus, so it detects a change on those positions but doesn't prove a rule unchanged: every change to a rule is also reviewed by reading it. The corpus has two parts:

- **A walk of 100,000 positions** from the start, each move drawn from the sorted legal moves, so a change to move generation's order changes nothing.
- **Positions from our own self-play training set,** in `corpus.txt.gz` beside the tagger, which is only ever appended to: a real sample of the set, then for each type 50 members and 50 non-members drawn under a seed that names the type. Where the set holds fewer than 50 members of a type, the corpus takes them all. A draw never takes a line the corpus already holds, so a type drawn again after its rule changes adds positions the corpus lacked. `training tag-corpus` draws them.

From 1.0.0, the tagger's `testdata/versions.txt` holds each released version's entry: the corpus length and hash it was hashed over, the games it was drawn from, and each type's bit, name, fingerprint, member count and whether it is context. Tests require each new version to be exactly the bump its change demands: MAJOR when a released type's fingerprint changes over its own release's lines, a released bit loses its name, or a type moves into or out of the context set, MINOR when types are only added, and PATCH otherwise. They also require every type to have at least 50 members, or all the set held, and 50 non-members in the corpus, because a type that never fires has a fingerprint no change can move.

| Version | Date | Fingerprint | Change |
|---|---|---|---|
| 0.1.0 | 2026-12-28 | 238963d3ca3f48af1dd54fca43c96f92ebdae7b812f7ac368a9e69c08d4a90c2 | The first tagger: 41 types from taxonomy draft 3, without trapped-piece and hanging-piece. |
| 0.2.0 | 2026-12-28 | 245b0f32e0b96b93dc43b12bcdc697e0d049731152d5d782c1040245467e4a5b | king-in-center drops its rank clause: the king may be anywhere on the d- or e-file. Three names take American spelling: locked-centre, open-centre and king-in-centre become locked-center, open-center and king-in-center. |
| 0.3.0 | 2026-12-28 | 1526311b9c49e607b151515d8874cbfc6e5ccbf3274e04d2516d5b65842ba1d2 | locked-center takes its own rule and is no longer the Locked start's: its rams need not be on adjacent files, one must be on the d- or e-file, and the d- and e-files each need a pawn. thin-shield takes its own rule and is no longer the Attacking start's, eval's king-safety trigger: two pieces must attack squares next to the king, with no x-rays. New meanings for locked-center, open-center, backward-pawn, space-edge, thin-shield, king-in-center and outpost; the five others keep their rules. |
| 0.4.0 | 2026-12-29 | c16ead92220ae063b9da5ea1f87191c399c0ece65f590f2d31db78d1a1188d1f | king-in-center's material clause counts value, as its meaning says: both sides' knights, bishops, rooks and queens must be worth more than 31 of their starting 62, at 3, 3, 5 and 9, in place of phase 15 or more. Its meaning names the points. Every other type tags as before. |
| 1.0.0 | 2026-12-29 | c0b347b06a539bd1f60fb1c9c9df4c7edcab966dd04f6a8e8f3a4ae9a55d9bfd | The first released list, approved by the owner after all seven judgment types passed their blind checks: 0.4.0's 41 types, with their rules, meanings and bits unchanged. The fingerprint now covers the walk and the corpus's first 8,196 lines, drawn from the v1.0.0 self-play training set: a real sample of 4,096 positions, then 50 members and 50 non-members of each type. |
| 2.0.0 | 2026-12-30 | 85c48c56ed92edd6cfb2260b7b6ad79ebe623b531893c82af1e113ceadb974c4 | kings-uncastled takes a new rule, approved by the owner: with phase 17 or more, each king is on its own first rank, on the d- or e-file or with an own rook on that rank on its corner side. It keeps every position 1.0.0 tagged and every Chess960 start, and adds kings that moved along the back rank without castling. Every other type tags as before. Clearer sentences for 21 types and clearer rules for imb-rook-v-bishop-and-knight and imb-queen-v-three-minors state conditions the code already checked. The corpus gains 100 lines: 50 members and 50 non-members of kings-uncastled, drawn from the same training set, none already in it. |
