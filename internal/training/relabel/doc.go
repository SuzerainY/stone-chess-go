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
// Relabeller's own hard and soft node limits. The new search is judged by
// every one of netdata's rules, in their order, with its best move as the
// move played, as netdata.SearchVerdict does. The rules that read only the
// board passed when netdata selected the position, so the new search fails
// by a best move that captures or promotes, a mate score, a score beyond
// netdata.ScoreLimit either way, or a cut by the hard limit. A best move that
// captures means the score holds a tactic, which a net that sees only the
// position cannot, as netdata refuses such a move in the games. A position
// the new search fails is left out of both sets and counted by its verdict,
// so the two sets hold the same positions in the same order. The run's own
// searches passed every rule when netdata selected them, so searching again
// at the run's own limits gives back every label. Otherwise
// Relabel hands each kept pair to its caller as the original board and the
// same board with the new score, in the order of the Items.
//
// The searches run on a pool of workers, each with its own searcher made
// once, and the result is the same for any number of them. Counts records
// the positions searched, their nodes and depths, and each verdict.
package relabel
