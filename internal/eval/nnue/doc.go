// Package nnue owns the neural network evaluation: reading a quantised net,
// building its accumulator for a position, and scoring the position in
// centipawns from the side to move's view.
//
// The net is (768→256)×2→1 with SCReLU. Each perspective, White's and
// Black's, sees 768 inputs, one per colour, piece type and square: the input
// of a piece is 384 if it is the perspective's opponent's, plus 64 times its
// type, plus its square, mirrored by rank for Black's perspective. The
// accumulator holds the hidden layer of both perspectives, the bias plus the
// weights of every piece's input.
//
// A net file is bullet's quantised output, little-endian int16 throughout:
// the hidden weights, 256 for each input in input order; the hidden bias;
// the output weights, 256 for the side to move's perspective then 256 for
// the other's; the output bias; then bullet's padding to a multiple of 64
// bytes, the word "bullet" repeated. Parse refuses any other file.
//
// The hidden layer is quantised by QA = 255 and the output weights by
// QB = 64, after bullet's clip of every weight to ±1.98. Parse refuses a net
// whose hidden weights or biases exceed 1.98 QA or whose output weights
// exceed 1.98 QB, because the bounds are what keep the accumulator within
// int16: 32 pieces and the bias, each at most 505, sum to at most 16,665.
//
// Evaluate computes what bullet's reference inference computes, without its
// overflow: for each perspective, the side to move's first, the sum over the
// hidden layer of the activation clamped to [0, QA], squared, times its
// output weight; then the two sums added, divided by QA, plus the output
// bias, times the net's scale, divided by QA × QB. Every division truncates
// toward zero. One perspective's sum is at most 256 × 255² × 127, which fits
// in int32, and is kept there because vector kernels sum in int32 lanes; a
// wider hidden layer must prove its own bound. Everything after it is in int,
// where no net that Parse accepts can overflow, so a score is the true value
// and never a wrapped one. Bullet adds both perspectives in one int32, which
// can wrap; wherever it does not, the scores are equal. A position and its
// colour-flipped mirror have the same inputs from the side to move's view
// and score the same.
//
// The input table has an entry for chess.NoPiece and chess.NoSquare, so an
// entry of board's Changes that changes nothing still indexes it without a
// guard; no update reads its row.
//
// A Stack follows the search: one accumulator per ply, allocated once for
// the deepest ply it will reach, with the root's built by Reset. Its Make
// reads board's Changes for the move before making it and writes the next
// ply's accumulator from the current one, so Unmake only steps back and the
// current one is never modified. The update is chosen by the shape of the
// changes, from a table indexed by how many second entries are present: a
// move or a promotion adds one row and removes one, a capture or en passant
// removes two, castling adds two and removes two. Each shape is one pass
// over the hidden layer for each perspective. The int16 sums wrap, so the
// order of additions and removals does not matter, and the result is the
// accumulator Refresh builds, which tests check after every move and unmake
// of the perft walks, random playouts with null moves, and a fuzz test. A
// shape's inputs pass by value, because a pointer through the table of
// functions would escape and allocate on every move. MakeNull copies the
// current accumulator to the next ply, because a null move changes no piece.
// Board never imports this package: the Stack wraps board's Make and Unmake,
// so the search cannot make a move without its update or in the wrong order.
// The Stack's Evaluate scores the position at the current ply from its
// accumulator. Built with the nnuerefresh tag, it builds that accumulator
// again with Refresh first, so the bench under the tag, which make
// nnue-refresh runs and CI checks, counts the same nodes only if every
// incremental update the bench reaches is exact.
//
// Embedded is the engine's net, compiled in from stone-<first 8 hex digits
// of its SHA-256>.nnue with EmbeddedScale; tests check that the name matches
// the file and that Parse accepts it, so decoding it without Parse's checks
// cannot fail. EmbeddedSHA256 is the file's hash, the fingerprint training
// data records for the evaluation.
//
// The kernels, the three row updates and the activated output sum, have a
// scalar version in kernels.go that is the reference and is always built
// and tested. Built with GOEXPERIMENT=simd and GOAMD64=v3, kernels_simd.go
// gives them AVX2 versions from simd/archsimd, 16 int16 lanes at a time;
// kernels_other.go uses the scalar ones in every other build, wasm and arm64
// included. v3 guarantees AVX2, so nothing checks the CPU at run time. The
// output sum clamps to [0, QA], multiplies by the weight in int16, which
// cannot overflow because 255 × 127 fits, then multiplies by the clamped
// value again with pairwise sums into int32 lanes. Nothing saturates and the
// row updates wrap as the scalar ones do, so both versions agree bit for
// bit, which a fuzz test checks from rows at the clip, at both ends of
// int16, and of the largest sum.
package nnue
