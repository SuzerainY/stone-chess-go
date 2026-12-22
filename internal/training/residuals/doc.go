// Package residuals measures how far the evaluation misjudges sides that
// show a pattern, such as weaker pawn structure or rooks on open files,
// before and after a term for it is fitted. It is a tool package: the engine
// never imports it.
//
// Its rules are fixed before any result is computed, and the code follows
// them as written. Each labelled position, one line of "FEN result" as
// internal/training/positions writes them, is judged for every pattern, each
// counted with the evaluation's own feature function, so the tool and the
// term share one definition: Isolated, opposed and unopposed together, and
// Backward, opposed and unopposed together, from eval.CountPawnDefects, as is
// Doubled; RookOpen and RookHalfOpen, the rooks on open and on half-open
// files, from eval.CountRookFiles. A pattern's side is the colour with more
// of it than its opponent, and a position where both have as many shows no
// side for that pattern.
//
// Each pattern is judged within its population, a table by pattern: the pawn
// patterns in every position, the rook patterns only in positions where each
// side has a rook and eval.Phase is at least 6. A position outside a
// pattern's population adds nothing to it.
//
// A side's residual is R - P, with R its game's result from its view, 1, 1/2
// or 0, P = 1 / (1 + e^(-K × E)), and E eval.Evaluate's score from its view.
// Each residual is weighted by P(1 - P), as the fit weighs its errors, so a
// pattern's mean is the sum of weight times residual over the sum of weights.
// The sides without a pattern are the other sides of its population: the
// opponent of the side showing it, and both sides of a position that shows
// no side. Their mean is reported beside it. The two sides of one position
// have opposite residuals of equal weight, so the sides without a pattern
// sum to minus the sides showing it, and their mean is that sum over their
// own weight: it follows from the pattern's mean, and the tests hold it.
// For each pair of patterns the report also counts the sides showing both.
//
// A PatternSet names the patterns a run reports and gates; the rest are
// counted but not reported. ReadBlocks cuts the lines, in their order, into
// blocks of BlockLines, the last perhaps shorter, with one Stats each.
// Intervals draws Resamples resamples of as many blocks as there are, with
// replacement, from chess.SplitMix seeded with Seed, all patterns sharing the
// draws, so a pattern's interval does not depend on which others are chosen;
// a resample's mean for a pattern is its blocks' summed weighted residuals
// over their summed weights. The 95% interval is the 2.5th to the 97.5th
// percentile of those means by nearest rank: the ceil(q × n)-th smallest of
// n. A resample in which a chosen pattern has no side leaves its mean
// undefined, and is an error.
//
// A pattern is beyond the noise when its interval does not contain 0, and
// the table says on which side of 0 it lies. The after-fit gate compares a
// report with the one made before the fit, read back from its "gate" lines,
// which must name exactly the patterns chosen after. A table by pattern says
// which patterns are gated: a pawn pattern when it was beyond the noise
// before, on either side, and a rook pattern only when it was beyond the
// noise above 0, the side a bonus for the rooks corrects; the rook
// patterns' order check keeps their weights at 0 or more, so the fit cannot
// move a pattern below 0. Each gated pattern passes when its mean after is
// at most half its mean before in size, on either side of 0, or its
// interval after contains 0. The gate passes when every gated pattern
// passes.
package residuals
