// Package eval owns the static evaluation: a score in centipawns from the
// side to move's view, computed from scratch for each position. The terms
// are Phase 2's, Phase 4's passed pawns, and Phase 5's mobility, king safety,
// pawn structure and rooks on open files; their values are fitted to the
// results of self-play games by training texel-fit, and later in Phase 5
// NNUE replaces them.
//
// Evaluate runs in a fixed order, and the reference values in the tests pin
// it:
//  1. White's middlegame and endgame sums: material and placement from the
//     piece-square tables, plus the bishop pair for each side that has
//     bishops on both colours, plus the passed pawns, plus mobility and
//     king safety, plus the weak pawns, plus the rooks on open and half-open
//     files;
//  2. the taper between them by a game phase from material: knight and
//     bishop 1, rook 2, queen 4, capped at 24 so extra promoted pieces
//     cannot push it past the middlegame;
//  3. the mop-up term, untapered, when one side has a bare king and the
//     other has mating material: a queen or rook, bishops on both colours,
//     or a bishop and a knight. Pawns are not mating material. The term
//     replaces both kings' placement, rewards driving the bare king to the
//     edge and bringing the kings together, and with exactly a bishop and a
//     knight also rewards driving it to a corner of the bishop's colour.
//     MopUpApplies says whether it does, for tools that must leave such
//     positions out;
//  4. the drawish scale: the score is quartered when the side it favours
//     has no pawns and leads by at most a minor piece's endgame value in
//     pieces, the larger of the knight's and the bishop's;
//  5. the sign for the side to move, then the tempo, tapered by phase.
//
// Every division truncates toward zero, never shifts, because truncation is
// symmetric under negation: a position and its colour-flipped mirror score
// the same for the side to move, and the tests check it.
//
// A pawn is passed when no enemy pawn stands ahead of it on its own or an
// adjacent file, and no own pawn stands ahead of it on its file. Its stop
// square is the square in front; it is free when empty and not adjacent to
// the enemy king. With a the relative rank less 2 and A = a(a+1)/2, a passer
// scores passerMG times A in the middlegame and passerEGBase plus passerEG
// times A in the endgame, a free one freePasserMG and freePasserEG times A
// more, and from the fourth rank (rank - 3) times passerEnemyKingEG min(dE, 5)
// less passerOwnKingEG min(dO, 5) in the endgame, where dE and dO are the
// enemy and own kings' king-move distances to the stop square, and the rank
// is counted from the pawn's own side. The shape is a rule and the seven
// weights are fitted. Each side's pawns are seen from White's side of
// the board, Black's by a byte swap, so one table by square and fills toward
// the first rank serve both colours.
//
// Mobility counts, for each knight, bishop, rook and queen, the squares it
// attacks in its side's mobility area, and scores the count from a table per
// piece type and half, one value for each count the piece can reach: 0 to 8
// for a knight, 13 for a bishop, 14 for a rook and 27 for a queen. The area
// is every square except those the enemy pawns attack, the side's own king,
// and its own pawns that are blocked by any piece or still on their second or
// third rank; squares holding other pieces of either side count. Bishops see
// through their own queens, rooks through their own rooks and queens along
// their file but never along a rank, and a queen through nothing. Pins are
// ignored. The tables the evaluation reads
// have 64 entries per piece type, indexed by the count masked to six bits,
// so every count has an entry and the lookup needs no bounds check. Each
// entry packs the two halves into one int64, the endgame value times 2^32
// plus the middlegame value, so a piece costs one load and one add; a sum of
// entries unpacks exactly while each half's sum fits in 32 bits.
//
// King safety reads the same attack sets in the same pass, so each slider is
// looked up once for both terms. For each side it counts danger units
// against the enemy king. The king's zone is the nine squares around the
// king's square moved onto files b to g and ranks 2 to 7, so every zone has
// nine squares. Each knight, bishop, rook and queen whose attack set,
// before the mobility area is applied, touches the zone is an attacker,
// worth 2, 2, 3 and 5 units, counted only when there are at least two.
// Checks, defenders, pins and pawns are not counted. A side with no queen
// aims at no zone, so it has no units and skips the zone's lookup, and the
// units stop at 20. The units are rules. The table, one middlegame value for
// each count from 0 to 20, scores the attacking side, which is the
// defender's danger seen from White's view, and has no endgame half. Each
// side reads exactly one entry, so a constant added to every entry cancels:
// Centre keeps the entry for 0 at 0, and it is pinned. The danger table has
// 32 entries indexed by the count masked to five bits, so the lookup needs
// no bounds check. KingZone and ZoneAttackers give tools the zone and a
// side's count of attackers, so a tool that picks positions by king safety
// uses the term's own definition.
//
// CountPawnDefects counts a side's weak pawns, each side's pawns seen from
// its own side as the passed pawns are, with set-wise fills. A pawn is
// isolated when no pawn of its side stands on an adjacent file. It is
// backward when it is not isolated, no pawn of its side on an adjacent file
// stands on its rank or behind it, and an enemy pawn attacks its stop square;
// such a pawn is never passed. Each isolated or backward pawn is opposed when
// an enemy pawn stands ahead of it on its file, and unopposed otherwise, when
// its file is half-open for the enemy's rooks. Doubled counts, for each file,
// the side's pawns on it less one. Each of the five counts is scored by a
// middlegame and an endgame weight, ten in all, with no table by file or
// rank: placement already carries the file, and an isolated passer takes
// both its passer bonus and its isolated weight. Tools read the counts too,
// so their patterns follow the evaluation's definition.
//
// CountRookFiles counts a side's rooks on open files, with no pawn of either
// side, and on half-open files, with no pawn of its own and at least one of
// the enemy's, so no file is both. It reads each side's files from a fill of
// its pawns, and each rook counts, so two rooks on one file count twice.
// Each count is scored by a middlegame and an endgame weight, four in all,
// with no table by file or rank, no extra for a doubled pair and no
// condition on the pawns the file holds. The evaluation computes the file
// sets from the pawns for each position, beside the pawn entry rather than in
// it, and only the difference of the two sides' counts is multiplied. Tools
// read the counts too, as they read the weak pawns.
//
// Every value the evaluation adds is one entry of the weights table, indexed
// by a named weight, by a half, piece type and square, or by a half, piece
// type and mobility count, or by a count of danger units, so a tuner can
// read and rewrite them all in one place;
// each term multiplies its weight by a feature of the position, and a product
// of two values is split into two weights. The drawish margin reads the
// minor pieces' endgame values, so it follows the material. Rules stay named
// constants outside the table: ranks, caps, phase weights, the drawish
// divisor, and the mop-up's values, because the mop-up fires only against a
// bare king, where every position is a win, so a fit would only inflate them.
// The sentinel weight noWeight is always zero and gives the king's material.
// Each weight belongs to one half: the middlegame, the endgame, or, for the
// tempo alone, the side to move's middlegame, which is added after the sign.
//
// A Trace is what the Texel tuner fits: for one position, how many times each
// weight counts from White's view, with the phase, the side to move and
// whether the drawish scale applies. Trace.Evaluate multiplies the counts by
// a set of weights and runs the same taper, scale, sign and tempo, so with
// the current weights it equals Evaluate exactly; a test holds that on every
// position of the suites and of long random walks. The counts come from the
// evaluation's own feature functions: TraceOf counts each piece once for its
// material, once for its placement on its square and, for a mobile piece,
// once for its mobility count, in each half, each side once for its danger
// units, its weak pawns and its rooks on open and half-open files, and the
// passers, the bishop pair, mobility, king safety, the weak pawns, the rook
// files and the scale read the same helpers Evaluate does. Trace.Weak
// tallies, for each defect, the sides showing it, and Trace.Rooks, for each
// kind of file, the sides with a rook on one. The scale's
// stronger side is taken at the current weights. A position where the mop-up
// fires has no trace: its values are rules, not weights. Trace.Coefficients
// gives the tuner each weight's coefficient in White's score before the
// divisions truncate: the count times the phase's share of its half, over
// the drawish divisor, and for the tempo times the side to move's sign
// instead; times the weights it is within 3 of Evaluate from White's view.
//
// The weights' values are in weightvalues.go, alone, because training
// texel-fit writes that file. The first NumNamed weights each have a named
// constant; the placement weights follow them, one for each half, piece type
// and square, then the mobility weights, one for each half, mobile piece type
// and count, then the danger weights, one for each count of units, and the
// sentinel follows those, so the first NumTuned weights are tuned.
// WeightIdentifier gives a named weight its constant's name, which
// a test holds to the declarations, a placement weight a name such as nMG@f3,
// a mobility weight one such as bEG#7, and a danger weight one such as
// danger#12. In the file each placement table
// is eight rows of eight, rank 8 first, as a board is printed; a pawn's
// entries on ranks 1 and 8 are 0, since no pawn stands there. Each mobility
// table lists its counts from 0, ten to a row.
//
// The piece-square tables hold material and placement together, indexed by
// piece and square, each entry packed as the mobility entries are, with each
// piece's phase weight beside them. They are
// built once by newPieceSquareTables from a function giving White's values
// for a piece type on a square: its material plus its placement there. The
// placement is a value for each square, not a rule, because a rule cannot
// say that a knight on f3 differs from one on c3, and it has no left-right
// symmetry, since kingside and queenside differ once the kings castle.
// Black's entries are White's on the rank-mirrored square, negated, so one
// loop over the piece bitboards sums White's view and the phase with no
// branch on colour.
// The kings are outside that loop, so the mop-up can leave them out; each
// side has exactly one, so their two entries are read directly.
//
// Weights.PieceSquare gives a piece's material plus its placement on a
// square, the value the tables hold, and Occupiable the squares a piece can
// stand on, every square but a pawn's first and last ranks.
//
// Centre is for the tuner: it moves each placement table's mean, over the
// squares its piece can stand on, into that piece's material, and subtracts
// the kings' means, which have no material and cancel between the two kings.
// It also moves each mobility table's value at its piece's reference count,
// 4 for a knight, 6 for a bishop or rook and 12 for a queen, into that
// piece's material, so material is the value of a piece with typical
// mobility and the reference entry is always 0. No position's score
// changes, since each piece counts its material, one placement entry and, if
// it is mobile, one mobility entry. Pinned names the reference entries, which
// a tuner must leave at 0.
//
// What the pawns alone decide, their score (material, placement and weak
// pawns) and each side's passed pawns, is computed into a pawn entry before
// the rest of the evaluation reads it. Evaluate fills a fresh entry each time and stays a
// pure function. A PawnCache is a table of 4,096 entries for a searcher to
// own: PawnCache.Evaluate looks the entry up by a multiply-shift of the two
// pawn bitboards and refills it when the bitboards it holds differ, so it is
// keyed exactly, never stale, and scores every position as Evaluate does,
// which the tests check on every traced position, a hit and a miss each. The
// zero entry is the entry of a position with no pawns, so a fresh cache needs
// no clearing. The pawns' phase weight is 0, so the table sum over the other
// pieces gives the same phase.
//
// Phase gives the same game phase, 0 to MaxPhase, for time management to
// estimate the moves left. It reuses the table sum, which costs about as
// much as an evaluation, so it is meant for once per search, not per node.
//
// The sums are not kept incrementally in board: the values would have to
// live below eval, and Phase 5's NNUE accumulator is the incremental design.
package eval
