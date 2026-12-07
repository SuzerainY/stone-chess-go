// Package eval owns the static evaluation: a score in centipawns from the
// side to move's view, computed from scratch for each position.
//
// The score is tapered between a middlegame and an endgame score by a game
// phase computed from material: knight and bishop 1, rook 2, queen 4, capped
// at 24 so extra promoted pieces cannot push it past the middlegame. taper
// divides with Go's truncation toward zero, which is symmetric under
// negation, so mirroring a position negates its score exactly.
//
// The piece-square tables hold material and placement together, indexed by
// piece and square. They are built once by newPieceSquareTables from two
// functions that give White's value for a piece type on a square. Black's
// entries are White's on the rank-mirrored square, negated. Summing the
// tables is then one loop over the twelve piece bitboards with no branch on
// colour, giving a score from White's view.
//
// The sums are not kept incrementally in board: the values would have to
// live below eval, and Phase 5 replaces them with NNUE, whose accumulator is
// the incremental design.
package eval
