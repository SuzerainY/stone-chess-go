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
// A Collector takes candidates from the held-out games of a labelled self-play
// run, those a netdata.Selector puts in its Validation set, with netdata's own
// selection rules, until an imbalance has CandidatesPerClass, and keeps them by
// imbalance in the order they were met. Once the probe is labelled, a TopUp
// fills each imbalance that keeps fewer positions than its entry in Minimums,
// kept as Score keeps them: the reference engine's filter and the cap. Its
// candidates come from directories of PGN games, in order: our gauntlet games
// first, then SPRT and LTC games, never anyone else's. A PGN game gives at most
// one position for each such imbalance, where it reaches it, by the rules that
// read only the position and the move, since PGN games carry no labels; a
// position whose key the probe holds or took before is refused, and so is one
// the run's training set kept, which netdata.Selector.Kept tells for the
// position and its colour flip alike. The candidates are labelled in the order
// they were met, a batch at a time, and each is added to the probe until its
// imbalance keeps its minimum, so the result does not depend on the batch; when
// the games run out first, the imbalance stays short and the gate reports it.
// TopUp.Text gives each imbalance's kept positions before and after, and each
// source's candidates, labelled, added and kept positions.
//
// The probe file holds one position a line, in tab-separated cells: the
// imbalance's name, the source, self-play or the PGN directory's name, and
// the FEN as board.Position writes it. A labelled file begins with the line
// "evaluation <fingerprint>", the evaluation that scored its baseline, and
// adds two cells to each line: the reference engine's win, draw and loss
// chances per mille from the side to move's view, which sum to 1000, and
// the baseline's score in centipawns from the same view. Parse refuses any
// other line, a FEN written any other way, and a position that is not in its
// imbalance, so a probe file read back is the one written.
//
// The baseline is frozen in the file because the evaluation it stands for,
// `v1.0.0`'s hand-written one, leaves the engine once the net replaces it,
// and every later net is still gated against it. A Labeller refuses to label
// unless the fingerprint it is given, the build's hand-written evaluation's
// from selfplay.HCEFingerprint, is BaselineEvaluation, and Score
// refuses a file labelled under any other. A Labeller searches each
// position with its own engine search: "ucinewgame", then "go nodes" from
// the position alone, on one thread with UCI_ShowWDL on, with one engine per
// job; the engine's last exact line gives the chances. Then it stores the
// baseline's score of each position.
//
// Score selects from each imbalance's candidates, in file order, in three
// fixed steps. First it drops a decided position, one whose expected score,
// the win chance plus half the draw chance, lies outside LowestExpectedMil
// to HighestExpectedMil per mille: the filter reads neither evaluator, so
// both are judged on the same positions, and a decided position would
// dilute the mean error and hide a net that misjudges how large an
// imbalance is. Then it keeps the first MaxPerClass of the rest. Then the
// gate requires the kept positions to number at least the imbalance's entry
// in Minimums.
//
// Each kept position is judged with the stored baseline score and the net's,
// both in centipawns from the side to move's view, through one sigmoid,
// 1 / (1 + e^(-K × score)), with the baseline's K; a net's scale maps its
// output to the baseline's centipawns before it gets here. A miss is the
// predicted chance less the expected score. Each imbalance reports its
// candidates, those dropped, those capped and those kept, with the
// candidates and kept positions of each source; each judge's mean absolute
// and mean signed miss; and the gap, the net's mean absolute miss less the
// baseline's. The rook against bishop and knight and the exchange for a pawn
// are also reported with queens on and with queens off, each with its count.
// The gate reads only the gap over the whole imbalance: it passes when the
// imbalance has its minimum of kept positions and a gap of at most MaxGap.
package imbalance
