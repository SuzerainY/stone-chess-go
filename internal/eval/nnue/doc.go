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
package nnue
