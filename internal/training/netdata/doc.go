// Package netdata selects the positions a network trains on from a labelled
// self-play run, one whose searches had a soft node limit, as selfplay
// describes it. It is a tool package: the engine never imports it. It writes
// no file: a Selector hands each position it keeps to its caller as a Record,
// with the label the game's own search gave it, the game's result and how the
// game ended, and counts what it did. NewSelector refuses a run without labels.
//
// A Selector reads the games of one run in order of their numbers. A game
// that ended at the ply cap has no result and is dropped whole. In the
// others, the positions before ply OpeningPlies of a game from the standard
// position, or before the end of its start's plies for an attacking game,
// are refused as Opening. Every later position from which the game played a
// move gets a Verdict from the rules in order, the first that refuses it
// naming it: the side to move is in check; the move played, the search's
// best, captures or promotes; the halfmove clock is HalfmoveLimit or more;
// the position was met earlier in its game, as board's Repeated tells; the
// score is a mate; the score is beyond ScoreLimit either way; the position
// is a dead rook-pawn draw. That last is the only rule that refuses a
// position for being drawn, because Stone scores it badly wrong: one side
// has its king, pawns on one rook file and perhaps bishops, none on a square
// of the promotion corner's shade; the other has only its king, on that
// corner or next to it. A defender's pawn can queen or take away the
// stalemate, so a position with one stays. No rule reads the game's result,
// so a score that disagrees with it stays, for the training's blend of the
// two to weigh. A label whose search
// a limit cut short, or whose line ends in a draw on a position the game
// reached before, is kept and counted.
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
// salt, and the game's number, each taken unless one already taken is fewer
// than MinPlyGap plies away, so plies i and i+MinPlyGap can both be taken,
// or unless a position of this game taken before it has its key. The draw is
// a pure function of the games read so far.
//
// One game in HeldOutOneIn is held out for validation. SetOf draws the set
// from chess.NumberedSplitMix of heldOutSalt, a constant that no run changes,
// and the game's number, so the rule is the same in every generation and
// validation losses compare from net to net. The training set is selected
// first, by a Selector from NewSelector, which reads only Train games. Its
// Validation Selector then reads the run again and selects from the held-out
// games, refusing any position whose key the training set kept and counting
// it as InTraining, so no position, nor its colour flip, is in both sets, the
// training set keeps its copy and a held-out game keeps its other positions.
//
// Counts records, for one set, the games by how they ended, every verdict,
// the candidates refused as kept before, the positions kept by how their game
// ended, those with a cut or repetition label, and the kept positions by
// eval.Phase, the weight of the pieces other than pawns and kings.
package netdata
