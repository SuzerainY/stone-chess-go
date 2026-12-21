// Package pawnresiduals measures how far the evaluation misjudges sides with
// weaker pawn structure, before and after a pawn-structure term is fitted.
// It is a tool package: the engine never imports it.
//
// Its rules were fixed before any result was computed, and the code follows
// them as written. Each labelled position, one line of "FEN result" as
// internal/training/positions writes them, is judged for three patterns,
// each counted with eval.CountPawnDefects, so the tool and the term share one
// definition: Isolated, opposed and unopposed together; Backward, opposed and
// unopposed together; and Doubled. A pattern's side is the colour with more
// of it than its opponent, and a position where both have as many shows no
// side for that pattern.
//
// A side's residual is R - P, with R its game's result from its view, 1, 1/2
// or 0, P = 1 / (1 + e^(-K × E)), and E eval.Evaluate's score from its view.
// Each residual is weighted by P(1 - P), as the fit weighs its errors, so a
// pattern's mean is the sum of weight times residual over the sum of weights.
//
// ReadBlocks cuts the lines, in their order, into blocks of BlockLines, the
// last perhaps shorter, with one Stats each. Intervals draws Resamples
// resamples of as many blocks as there are, with replacement, from
// chess.SplitMix seeded with Seed, all patterns sharing the draws; a
// resample's mean for a pattern is its blocks' summed weighted residuals over
// their summed weights. The 95% interval is the 2.5th to the 97.5th
// percentile of those means by nearest rank: the ceil(q × n)-th smallest of
// n. A resample in which a pattern has no side leaves its mean undefined, and
// is an error.
//
// A pattern is beyond the noise when its interval does not contain 0. The
// after-fit gate compares a report with the one made before the fit, read
// back from its "gate" lines. Only the patterns beyond the noise before are
// gated, and each passes when its mean after is at most half its mean before
// in size, on either side of 0, or its interval after contains 0. The gate
// passes when every gated pattern passes.
package pawnresiduals
