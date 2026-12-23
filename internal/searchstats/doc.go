// Package searchstats reports how the search spends its nodes on the bench,
// for work on move ordering and on reductions, such as LMR, that trust it. It
// is a tool package: the engine never imports it, and it changes nothing the
// engine computes.
//
// Run runs bench.Run at search.DefaultHashMB, so the positions, the depth
// and the node count are the Bench fingerprint's. It writes the number of
// second searches, the full-window searches of later moves whose scout beat
// alpha, with their share of the nodes and how many of them then failed low.
// It writes the late move reductions: the moves reduced, how many of them
// beat alpha and were searched again at full depth, how many of those beat
// alpha again, and that last count's share of the moves reduced. It writes
// the nodes that reverse futility pruning cut, the quiet moves that late
// move pruning skipped and the captures that SEE pruning skipped, each by
// depth. It writes the aspiration windows: the depths searched with one, how
// many of them were searched again and their share, how many failed low,
// high and both ways, and how many opened a side completely. It writes the
// nodes in check that the check extension searched at their own depth, and
// their share of the nodes. Then it writes
// the distribution of the main search's beta cutoffs, summed over the
// positions. Quiescence cutoffs are not counted. A row is the position in
// the node's move order of the move that cut, from 1; the last row gathers
// every later move. The columns are the move's kind: the table's move or the
// previous variation's, whatever it is; another capture or promotion;
// another quiet move, killers included. Two cumulative columns follow: the
// share of all cutoffs made by that move or an earlier one, and the same
// share among quiet cutoffs. The first row's cumulative share is the
// first-move cutoff rate.
//
// The counts are deterministic, like the node count, so two builds can be
// compared from one run each. The report is tab-separated text.
package searchstats
