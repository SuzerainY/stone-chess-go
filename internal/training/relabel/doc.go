// Package relabel searches the positions netdata selects from a labelled
// self-play run again, at other node limits, so two nets can train on the
// same positions under labels from two limits. It is a tool package: the
// engine never imports it.
//
// An Item is a selected position, with its game's history up to it, and the
// bullet board netdata writes for it. A Relabeller searches each Item's
// position as the run's own player searched it: from a cleared table of the
// run's size, after the game's moves up to it, so a repetition the game
// could reach counts as it did for the run's label, but with the
// Relabeller's own hard and soft node limits. The new label is judged by
// netdata's rules that read only a label, in their order: a mate score, a
// score beyond netdata.ScoreLimit either way, or a search the hard limit
// cut. A position the new label fails is left out of both sets and counted
// by its verdict, so the two sets hold the same positions in the same order.
// The run's own labels passed those rules when netdata selected them, so
// searching again at the run's own limits gives back every label. Otherwise
// Relabel hands each kept pair to its caller as the original board and the
// same board with the new score, in the order of the Items. Results runs
// the same searches and returns every result, in the order of the Items, for
// a caller that needs its depth, nodes and best move as well as its score.
//
// The searches run on a pool of workers, each with its own searcher made
// once, and the result is the same for any number of them. Counts records
// the positions searched, their nodes and depths, and each verdict.
//
// A Prober searches a Probe, a selected position with the run's own label
// and the game's move, again at the run's own limits, as the Relabeller
// does. The search must give back the label's score, depth and cut flag and
// the game's move, or Probe returns ErrNotReproduced, because the signals
// would describe another search. Its Signals are the last two depths the
// search completed, each with its score and best move, a zero Step standing
// for the previous one when only depth 1 completed; the nodes the search
// used, the labelling's cost of that position; the hand-written
// evaluation's static score, from the side to move as the label is; the
// number of legal moves; and the men on the board. Sampled draws a record of
// a set by its index from chess.NumberedSplitMix of a seed, about one in a
// given number, so a sample is a pure function of the seed and the set.
package relabel
