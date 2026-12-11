// Package eval owns the static evaluation: a score in centipawns from the
// side to move's view, computed from scratch for each position. The values
// are Phase 2's hand-written rules, and Phase 5 replaces them with NNUE.
//
// Evaluate runs in a fixed order, and the reference values in the tests pin
// it:
//  1. White's middlegame and endgame sums: material and placement from the
//     piece-square tables, plus the bishop pair for each side that has
//     bishops on both colours;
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
//     has no pawns and leads by at most a bishop's endgame value in pieces;
//  5. the sign for the side to move, then the tempo, 10 tapered by phase;
//  6. the fifty-move scale: the score times (200 - halfmove clock) / 200,
//     with the clock capped at board.FiftyMovePlies, so the score is halved
//     at the fifty-move limit and the search prefers the pawn moves and
//     captures that reset the clock. Evaluate never returns a mate score, so
//     mates are never scaled.
//
// Every division truncates toward zero, never shifts, because truncation is
// symmetric under negation: a position and its colour-flipped mirror score
// the same for the side to move, and the tests check it.
//
// The piece-square tables hold material and placement together, indexed by
// piece and square, with each piece's phase weight beside them. They are
// built once by newPieceSquareTables from a function giving White's values
// for a piece type on a square; each placement rule is a small function of
// file, rank, distance from the centre and knight mobility. Black's entries
// are White's on the rank-mirrored square, negated, so one loop over the
// piece bitboards sums White's view and the phase with no branch on colour.
// The kings are summed separately so the mop-up can leave them out.
//
// Phase gives the same game phase, 0 to MaxPhase, for time management to
// estimate the moves left. It reuses the table sum, which costs about as
// much as an evaluation, so it is meant for once per search, not per node.
//
// The sums are not kept incrementally in board: the values would have to
// live below eval, and Phase 5's NNUE accumulator is the incremental design.
package eval
