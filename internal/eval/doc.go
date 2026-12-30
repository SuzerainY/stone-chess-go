// Package eval owns the static evaluation: a score in centipawns from the
// side to move's view, computed from scratch for each position. The terms
// are Phase 2's, Phase 4's passed pawns, and Phase 5's mobility, king safety
// and pawn structure; their values were fitted to the results of self-play
// games by the Texel tuner, which left main when the net replaced this
// evaluation in the search, and its hooks with it; v1.0.0 keeps both. The
// values are frozen: a test holds selfplay's HCEFingerprint, a hash of
// Evaluate along a fixed random walk, to the one v1.0.0 recorded.
//
// Evaluate runs in a fixed order, and the reference values in the tests pin
// it:
//  1. White's middlegame and endgame sums: material and placement from the
//     piece-square tables, plus the bishop pair for each side that has
//     bishops on both colours, plus the passed pawns, plus mobility and
//     king safety, plus the weak pawns;
//  2. the taper between them by a game phase from material: knight and
//     bishop 1, rook 2, queen 4, capped at 24 so extra promoted pieces
//     cannot push it past the middlegame;
//  3. the mop-up term, untapered, when one side has a bare king and the
//     other has mating material: a queen or rook, bishops on both colours,
//     or a bishop and a knight. Pawns are not mating material. The term
//     replaces both kings' placement, rewards driving the bare king to the
//     edge and bringing the kings together, and with exactly a bishop and a
//     knight also rewards driving it to a corner of the bishop's colour;
//  4. the drawish scale: the score is quartered when the side it favours
//     has no pawns and leads by at most a minor piece's endgame value in
//     pieces, the larger of the knight's and the bishop's;
//  5. the sign for the side to move, then the tempo, tapered by phase.
//
// KnownWin is not part of Evaluate: the search uses it in place of the net
// where the mop-up applies. It scores the stronger side a level, heavyWin
// with a queen or rook and the lower minorPairWin without, plus winPoint for
// each point of its material (pawn 1, knight and bishop 3, rook 5, queen 9),
// plus the mop-up. The levels sit far enough apart that no position with
// only minor pieces and pawns, however many promoted, scores as much as a
// lone rook, so the search prefers the faster win when it can choose; MinKnownWin is
// above the score limit at which training data refuses a position, and
// MaxKnownWin, with every pawn promoted to a queen and the largest mop-up,
// stays below the search's clamp, so the mop-up still moves the score beside
// many queens. HasBareKing is the cheap test that comes first.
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
// side reads exactly one entry, and the entry for 0 is 0. The danger table has
// 32 entries indexed by the count masked to five bits, so the lookup needs
// no bounds check. KingZone and ZoneAttackers give tools the zone and a
// side's count of attackers, so a tool that picks positions by king safety
// uses the term's own definition.
//
// The weak pawns are counted for each side, each side's pawns seen from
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
// both its passer bonus and its isolated weight.
//
// Every value the evaluation adds is one entry of the weights table, indexed
// by a named weight, by a half, piece type and square, or by a half, piece
// type and mobility count, or by a count of danger units, so they are all
// in one place; each term multiplies its weight by a feature of the position, and a product
// of two values is split into two weights. The drawish margin reads the
// minor pieces' endgame values, so it follows the material. Rules stay named
// constants outside the table: ranks, caps, phase weights, the drawish
// divisor, and the mop-up's values, because the mop-up fires only against a
// bare king, where every position is a win, so a fit would only inflate them.
// The sentinel weight noWeight is always zero and gives the king's material.
//
// The weights' values are in weightvalues.go, alone, as the Texel tuner
// wrote them. The first numNamed weights each have a named
// constant; the placement weights follow them, one for each half, piece type
// and square, then the mobility weights, one for each half, mobile piece type
// and count, then the danger weights, one for each count of units, and the
// sentinel follows those. In the file each placement table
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
// What the pawns alone decide, their score (material, placement and weak
// pawns) and each side's passed pawns, is computed into a pawn entry before
// the rest of the evaluation reads it. Evaluate fills a fresh entry each time and stays a
// pure function. The pawns' phase weight is 0, so the table sum over the other
// pieces gives the same phase.
//
// Phase gives the same game phase, 0 to MaxPhase, for time management to
// estimate the moves left. It reuses the table sum, which costs about as
// much as an evaluation, so it is meant for once per search, not per node.
//
// The sums are not kept incrementally in board: the values would have to
// live below eval, and Phase 5's NNUE accumulator is the incremental design.
package eval
