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
// same board with the new score, in the order of the Items.
//
// The searches run on a pool of workers, each with its own searcher made
// once, and the result is the same for any number of them. Counts records
// the positions searched, their nodes and depths, and each verdict.
package relabel
