// Package imbalance builds and scores the imbalance probe, one of the checks
// a net passes before it plays any SPRT: it compares the net's win chances
// with a deep search by a reference engine on positions with a material
// imbalance, and blocks the net if it misjudges any imbalance by more than
// MaxGap of win chance beyond the baseline evaluation on the same positions.
// It is a tool package: the engine never imports it.
//
// Its rules are fixed before any result is computed. The imbalances, and when
// a game reaches one, are netdata's: netdata.ImbalanceOf names a position's
// imbalance, and a game reaches it at the first ply from the opening floor
// that has been in it for netdata.ImbalancePlies plies and whose position
// passes the selection rules. A game gives at most one position per
// imbalance, and a position whose key was taken before is not taken again.
//
// A Collector takes positions from two kinds of source, in the order they
// are given. First the held-out games of a labelled self-play run, those a
// netdata.Selector puts in its Validation set, with netdata's own selection
// rules, until an imbalance has MaxPerClass. Then each directory of PGN games
// named on the command line, in order: our gauntlet games first, then SPRT
// and LTC games. These only top up an imbalance still short of its entry in
// Minimums, and only to that minimum, so the held-out games stay the main
// source; their games carry no labels, so they pass netdata.PositionVerdict,
// the rules that read only the position and the move.
//
// The probe file holds one position a line, in three tab-separated cells:
// the imbalance's name, the source, self-play or the PGN directory's name,
// and the FEN as board.Position writes it. A labelled line adds a fourth,
// the reference engine's win, draw and loss chances per mille from the side
// to move's view, which sum to 1000. Parse refuses any other line, a FEN
// written any other way, and a position that is not in its imbalance, so
// a probe file read back is the one written.
//
// A Labeller labels each position with its own search: "ucinewgame", then
// "go nodes" from the position alone, on one thread with UCI_ShowWDL on,
// with one engine per job. The engine's last exact line gives the chances.
//
// Score judges each position with the baseline evaluation, `v1.0.0`'s, and
// the net, both in centipawns from the side to move's view, through one
// sigmoid, 1 / (1 + e^(-K × score)), with the baseline's K; a net's scale
// maps its output to the baseline's centipawns before it gets here. A miss
// is the predicted chance less the engine's expected score, the win chance
// plus half the draw chance. Each imbalance reports its positions, each
// judge's mean absolute and mean signed miss, and the gap, the net's mean
// absolute miss less the baseline's. The rook against bishop and knight and
// the exchange for a pawn are also reported with queens on and with queens
// off, each with its count. The gate reads only the gap over the whole
// imbalance: it passes when the imbalance has at least its minimum of
// positions and a gap of at most MaxGap. The report counts each imbalance's
// positions by source.
package imbalance
