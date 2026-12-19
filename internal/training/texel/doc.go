// Package texel fits the evaluation's weights to the results of self-play
// games, the Texel method. It is a tool package: the engine never imports
// it.
//
// A Set holds labelled positions as ReadSet reads them from the lines
// internal/training/positions writes: each position's eval.Coefficients,
// White's score's slope in each tuned weight, kept sparse in float32, and
// its game's result from White's view, 1, 0.5 or 0. A position the mop-up
// scores is refused, since its values are not weights. The model's score is
// the coefficients times the weights: Evaluate's value from White's view
// before its divisions truncate, with the drawish scale fixed as the
// current weights decide it.
//
// The loss is the mean squared difference between the result and
// sigmoid(K × score), with sigmoid(x) = 1 / (1 + e^-x). FitK finds K once, on
// the current weights, by golden-section search on its logarithm, and the fit
// then keeps it fixed: with K free, a fit could stretch every weight and
// match the results as well, and the search's margins are in centipawns.
//
// A Fit is full-batch gradient descent in float64 with Adam's step, its rate
// falling linearly to zero over the epochs, from the current weights. Each
// step adds a pull of strength λ toward the starting weights, the gradient of
// λ × the squared distance, so squares a piece rarely stands on keep their
// starting values, and Fit.Results runs one fit for each λ in a fixed grid,
// rounds each, and reports its training and held-out loss; Best is the
// lowest held-out loss. After every step eval.CentrePlacement moves each
// placement table's mean into its piece's material, which no position can
// tell apart from it, and centres the kings' tables; the starting weights
// are centred once the same way, so the pull never works against it. The positions are scored in blocks of
// blockSize by Fit.Workers goroutines, and the blocks' sums are added in
// order, so the fit is the same for any number of workers.
//
// ExactLoss scores the same lines through Trace.Evaluate instead, the
// evaluation's own integer arithmetic with its truncations, for the one
// figure kept on record: the chosen weights' held-out loss.
//
// GoSource writes a set of weights as internal/eval's weightvalues.go, in
// gofmt's form, which a test holds equal to the committed file for the
// current weights.
package texel
