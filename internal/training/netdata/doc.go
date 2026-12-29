// Package netdata selects the positions a network trains on from a labelled
// self-play run, one whose searches had a soft node limit, as selfplay
// describes it, and encodes them in bullet's format. It is a tool package:
// the engine never imports it. It opens no file: a Selector hands each
// position it keeps to its caller as a Record, with its ply in the game, the
// label the game's own search gave it, the game's result and how the game
// ended, and counts what it did. NewSelector refuses a run without labels.
//
// A Selector reads the games of one run in order of their numbers. A game
// that ended at the ply cap has no result and is dropped whole. In the
// others, the positions before ply OpeningPlies of a game from the standard
// position, or before the end of its start's plies for a game from an
// attacking start or a book line, are refused as Opening. A branch, as
// selfplay names it, leaves its parent at ply FirstForkPly or later, so
// either rule refuses the plies of its start. Every later position from which the game played a
// move gets a Verdict from the rules in order, the first that refuses it
// naming it: the side to move is in check; the move played, the search's
// best, captures or promotes; the halfmove clock is HalfmoveLimit or more;
// the position was met earlier in its game, as board's Repeated tells; the
// score is a mate; the score is beyond ScoreLimit either way; the position
// is a dead rook-pawn draw; the label's search was cut by the run's hard node
// limit. The dead rook-pawn draw is the only rule that refuses a position for
// being drawn, because Stone scores it badly wrong: one side has its king,
// pawns on one rook file and perhaps bishops, none on a square of the
// promotion corner's shade; the other has only its king, on that corner or
// next to it. A defender's pawn can queen or take away the stalemate, so a
// position with one stays. A cut label's search stopped partway through a
// depth, and finishing that depth often changes its score or its move. Its
// rule comes last, so its count is the positions no other rule refuses. The
// label still records the cut, so a later selection can keep it without new
// games. No rule reads the game's result,
// so a score that disagrees with it stays, for the training's blend of the
// two to weigh. A label whose line ends in a draw on a position the game
// reached before is kept and counted.
//
// A position's key is the Zobrist key of the position with White to move: its
// own key with White to move and board's FlippedKey with Black to move, so a
// position and its colour flip have one key and count as one. The keys kept
// are held in an open-addressing set of uint64 that doubles before it is
// three-quarters full, 8 bytes a slot, so 100 million keys fit in 1 GiB. A
// key is stored with its lowest bit set, so 0 can
// mark an empty slot; two keys that differ only in that bit count as one,
// which keeps 63 bits against false duplicates.
//
// A position that passes every rule is a candidate unless its key was kept
// before. From each game's candidates at most PerGame are drawn, in an order
// shuffled by chess.NumberedSplitMix of the run's seed, changed by a fixed
// salt and by a branch's kind and fork ply, and the game's number, so a game
// and its branches, which share its number, draw apart, each taken unless one already taken is fewer
// than MinPlyGap plies away, so plies i and i+MinPlyGap can both be taken,
// or unless a position of this game taken before it has its key. The draw is
// a pure function of the games read so far.
//
// One group of games in HeldOutOneIn is held out for validation. SetOf draws
// the set from chess.NumberedSplitMix of heldOutSalt, a constant that no run
// changes, and the group, so the rule is the same in every generation and
// validation losses compare from net to net. A game's group is its number,
// or for a game from a book line the line's index with the top bit set, so
// the games of one line, which share its first positions, and a game's
// branches, which share its number, are all in one set. The training set is selected
// first, by a Selector from NewSelector, which reads only Train games. Its
// Validation Selector then reads the run again and selects from the held-out
// games, refusing any position whose key the training set kept and counting
// it as InTraining, so no position, nor its colour flip, is in both sets, the
// training set keeps its copy and a held-out game keeps its other positions.
// Selector.Kept tells whether a Selector kept a position or its colour flip,
// so a probe can refuse positions the training set holds.
//
// A few material imbalances are too rare in the held-out games for the
// imbalance probe to measure, so a training game that reaches one of them is
// held out too, if its group falls in that imbalance's bucket:
// imbalanceHeldOutOneIn, drawn from chess.NumberedSplitMix of imbalanceSalt
// and the imbalance, then the group, so the rule is a pure function of the
// game and the same in every generation. ImbalanceOf names a position's
// imbalance from the material difference of either side, the first of
// imbalancePatterns that matches. A game reaches an imbalance at the first ply
// from the opening floor that has been in it for ImbalancePlies plies, so a
// trade in progress is not counted, and whose position passes every rule.
// Selector.Imbalances gives that ply for each imbalance, and the probe reads
// the same definition. Counts.HeldOutFor counts the games each set took for
// that reason, all of them in the Validation set.
//
// Counts records, for one set, the games by how they ended, every verdict,
// the candidates refused as kept before, the positions kept by how their game
// ended, those with a repetition label, and the kept positions by
// eval.Phase, the weight of the pieces other than pawns and kings.
//
// A Record is written as bullet's 32-byte ChessBoard, as bullet reads it at
// commit d8a6bee through the bulletformat crate 1.8.0: a BulletBoard, the
// position seen from the side to move, so a position with Black to move is
// mirrored rank for rank with its colours swapped. In little-endian order:
// the occupied squares as 8 bytes; one 4-bit piece for each, from a1 up, its
// colour (0 for the side to move) above its type, pawn 0 to king 5, two to a
// byte in 16 bytes; the score from the side to move's view as 2 bytes; the
// Outcome for the side to move, 0 a loss, 1 a draw and 2 a win; the side to
// move's king square; the other king's square mirrored rank for rank; and 3
// spare bytes. The first spare byte holds how the game ended, checkmate 0,
// stalemate 1, repetition 2, fifty moves 3, material 4, so a result can later
// be weighed by its ending with no other file; the other two are 0. Neither
// bullet nor bulletformat reads the spare bytes at that commit, so a newer
// bullet is checked again before it reads these files. ParseBullet reads a
// record back as untrusted input and refuses one that netdata would not
// write: fewer than 3 or more than 32 pieces, a piece type above king, a
// piece beyond the occupied squares, other than one king a side, a king
// square that does not match, a pawn on the first or last rank, an outcome
// above 2, an ending code above 4 or a spare byte other than 0. What it
// reads, BulletBoard.Append writes back byte for byte.
//
// Shuffle puts a set's records in an order drawn by a Fisher-Yates shuffle
// from chess.SplitMix of a seed, because bullet reads a file in order and its
// own shuffle seeds itself from the clock. The order depends only on the seed
// and the number of records, so two files of one length, such as the same
// positions under two labels, shuffled with one seed keep their records side
// by side.
package netdata
