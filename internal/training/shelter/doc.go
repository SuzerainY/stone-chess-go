// Package shelter measures how far the evaluation misjudges a king's pawn
// shelter and the enemy pawns storming it, before a term for them is built.
// It is a tool package: the engine never imports it.
//
// Its rules were fixed before any result was computed, and the code follows
// them as written. Each labelled position, one line of "FEN result" as
// internal/training/positions writes them, gives two position-sides, one for
// each colour D. A side is judged from D's view: ranks are counted from D's
// first rank, and when D's king is on files a to c the files are mirrored,
// a with h, b with g, c with f and d with e, so the king's wing is always
// files f to h, the shield files. A file's shield pawn is D's pawn on it
// nearest D's first rank among those on the king's rank or ahead of it.
//
// The population is every side whose king is on relative rank 1 or 2, on
// files a to c or f to h, in a position whose eval.Phase is at least 12.
// Judge gives each of its sides the patterns it shows:
//   - AdvancedOne (a1): on a shield file, the shield pawn is on relative
//     rank 3 and D has no pawn on rank 2 of that file;
//   - AdvancedTwo (a2): on a shield file, the shield pawn is on relative rank
//     4 or higher and D has no pawn on rank 2 or 3 of that file;
//   - MissingShield (b): some shield file has no shield pawn;
//   - OpenFile (c): the king's file or a file next to it has no pawn of D's;
//   - Storm (d): on a shield file, an enemy pawn stands ahead of the king's
//     rank on relative rank s + 2 or lower, where s is the rank of the shield
//     pawn on that file, or 2 when there is none.
//
// UncastledCentre (e) is for information only and judged apart from the
// population: D's king on files c to f, on relative rank 1 or 2, D with no
// castling right left, in a position with phase at least 12.
//
// A side's residual is R - 1 / (1 + e^(-K × E)), with R its game's result
// from D's view, 1, 1/2 or 0, and E eval.Evaluate's score from D's view.
// Stats sums the residuals of each pattern's sides, of the population's sides
// without each of a1 to d, and of the whole population, and counts how often
// two of a1 to d appear on the same side.
//
// ReadBlocks cuts the lines, in their order, into blocks of BlockLines, the
// last perhaps shorter, with one Stats each. Intervals draws Resamples
// resamples of as many blocks as there are, with replacement, from
// chess.SplitMix seeded with Seed; each resample's mean for a pattern is the
// sum of its blocks' residuals over the sum of their counts, all patterns
// sharing the draws. The 95% interval is the 2.5th to the 97.5th percentile of
// those means by nearest rank: the ceil(q × n)-th smallest of n. A resample in
// which a pattern has no side leaves its mean undefined, and is an error.
//
// A pattern is outside the noise when its whole interval is below 0. The
// rule's verdict is to build the term when at least MinBelowZero of a1 to d
// are outside the noise, and to stop otherwise.
package shelter
